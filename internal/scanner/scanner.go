// Package scanner provides container discovery and scanning functionality.
package scanner

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/docker-automation/dockup/internal/config"
	"github.com/docker-automation/dockup/internal/docker"
	"github.com/docker-automation/dockup/internal/models"
	"github.com/docker-automation/dockup/pkg/registry"
)

// Scanner scans Docker hosts for containers and checks for updates
type Scanner struct {
	dockerClients map[string]*docker.Client
	regManager    *registry.Manager
	labelParser   *config.LabelParser
	defaultPolicy config.DefaultPolicyConfig
	log           *logrus.Logger

	// Cache
	cacheMu    sync.RWMutex
	containers map[string]*models.Container
	lastScan   time.Time
}

// NewScanner creates a new container scanner
func NewScanner(
	dockerClients map[string]*docker.Client,
	regManager *registry.Manager,
	labelParser *config.LabelParser,
	defaultPolicy config.DefaultPolicyConfig,
	log *logrus.Logger,
) *Scanner {
	return &Scanner{
		dockerClients: dockerClients,
		regManager:    regManager,
		labelParser:   labelParser,
		defaultPolicy: defaultPolicy,
		log:           log,
		containers:    make(map[string]*models.Container),
	}
}

// ScanResult represents the result of a container scan
type ScanResult struct {
	Containers      []*models.Container
	UpdatesFound    int
	Errors          []ScanError
	Duration        time.Duration
	ScannedAt       time.Time
}

// ScanError represents an error during scanning
type ScanError struct {
	Host      string `json:"host"`
	Container string `json:"container,omitempty"`
	Error     string `json:"error"`
}

// Scan scans all Docker hosts for containers
func (s *Scanner) Scan(ctx context.Context) (*ScanResult, error) {
	startTime := time.Now()
	result := &ScanResult{
		ScannedAt: startTime,
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	
	for hostName, client := range s.dockerClients {
		wg.Add(1)
		go func(name string, cli *docker.Client) {
			defer wg.Done()
			
			containers, errs := s.scanHost(ctx, name, cli)
			
			mu.Lock()
			result.Containers = append(result.Containers, containers...)
			result.Errors = append(result.Errors, errs...)
			mu.Unlock()
		}(hostName, client)
	}

	wg.Wait()

	// Update cache
	s.cacheMu.Lock()
	s.containers = make(map[string]*models.Container)
	for _, c := range result.Containers {
		s.containers[c.UniqueID()] = c
		if c.UpdateAvailable {
			result.UpdatesFound++
		}
	}
	s.lastScan = time.Now()
	s.cacheMu.Unlock()

	result.Duration = time.Since(startTime)
	s.log.Infof("Scan completed: %d containers, %d updates available, %d errors in %v",
		len(result.Containers), result.UpdatesFound, len(result.Errors), result.Duration)

	return result, nil
}

// scanHost scans a single Docker host
func (s *Scanner) scanHost(ctx context.Context, hostName string, client *docker.Client) ([]*models.Container, []ScanError) {
	log := s.log.WithField("host", hostName)
	var containers []*models.Container
	var errors []ScanError

	// List containers
	rawContainers, err := client.ListContainers(ctx)
	if err != nil {
		log.Errorf("Failed to list containers: %v", err)
		errors = append(errors, ScanError{
			Host:  hostName,
			Error: fmt.Sprintf("Failed to list containers: %v", err),
		})
		return containers, errors
	}

	log.Debugf("Found %d containers", len(rawContainers))

	for _, raw := range rawContainers {
		container, err := s.processContainer(ctx, client, hostName, &raw)
		if err != nil {
			log.WithField("container", raw.Name).Warnf("Failed to process container: %v", err)
			errors = append(errors, ScanError{
				Host:      hostName,
				Container: raw.Name,
				Error:     err.Error(),
			})
			continue
		}
		containers = append(containers, container)
	}

	return containers, errors
}

// processContainer processes a single container and checks for updates
func (s *Scanner) processContainer(
	ctx context.Context,
	client *docker.Client,
	hostName string,
	raw *docker.ContainerInfo,
) (*models.Container, error) {
	log := s.log.WithFields(logrus.Fields{
		"host":      hostName,
		"container": raw.Name,
	})

	// Parse labels
	labels, err := s.labelParser.Parse(raw.Labels)
	if err != nil {
		return nil, fmt.Errorf("failed to parse labels: %w", err)
	}

	// Merge with defaults
	labels.MergeWithDefaults(s.defaultPolicy)

	// Parse image reference
	imageRef := models.ParseImageReference(raw.Image)

	// Create container model
	container := &models.Container{
		ID:        raw.ID,
		Name:      raw.Name,
		HostName:  hostName,
		Image:     raw.Image,
		ImageID:   raw.ImageID,
		Status:    raw.Status,
		State:     raw.State,
		Created:   raw.Created,
		Labels:    raw.Labels,
		Config:    labels,
		RawLabels: raw.Labels,
		ImageRef:  imageRef,
		Ports:     convertPorts(raw.Ports),
		Mounts:    convertMounts(raw.Mounts),
		Networks:  raw.Networks,
		Env:       raw.Env,
	}

	// Get image digest
	imageInfo, err := client.GetImage(ctx, raw.ImageID)
	if err != nil {
		log.Warnf("Failed to get image info: %v", err)
	} else if len(imageInfo.RepoDigests) > 0 {
		// Extract digest
		parts := strings.Split(imageInfo.RepoDigests[0], "@")
		if len(parts) == 2 {
			container.ImageDigest = parts[1]
		}
	}

	// Skip update check if not enabled
	if !labels.Enable {
		log.Debug("Auto-update not enabled, skipping update check")
		container.LastChecked = time.Now()
		return container, nil
	}

	// Check for updates
	if err := s.checkForUpdates(ctx, container); err != nil {
		log.Warnf("Failed to check for updates: %v", err)
	}

	container.LastChecked = time.Now()
	return container, nil
}

// checkForUpdates checks if a newer version is available for the container's image
func (s *Scanner) checkForUpdates(ctx context.Context, container *models.Container) error {
	log := s.log.WithFields(logrus.Fields{
		"container": container.Name,
		"image":     container.Image,
	})

	// Get the appropriate registry
	reg := s.regManager.GetRegistryForImage(container.ImageRef)
	if reg == nil {
		return fmt.Errorf("no registry found for image")
	}

	// Get repository name
	repo := container.ImageRef.Repository
	if container.ImageRef.IsOfficialImage() {
		repo = container.ImageRef.LibraryRepository()
	}

	// Check for new version
	tag := container.ImageRef.Tag
	if tag == "" {
		tag = "latest"
	}

	manifest, err := reg.GetManifest(ctx, repo, tag)
	if err != nil {
		return fmt.Errorf("failed to get manifest: %w", err)
	}

	// Compare digests
	if manifest.Digest != "" && container.ImageDigest != "" {
		if manifest.Digest != container.ImageDigest {
			log.Infof("Update available: current=%s, new=%s", 
				truncateDigest(container.ImageDigest), 
				truncateDigest(manifest.Digest))
			container.UpdateAvailable = true
			container.LatestImage = &models.ImageManifest{
				Digest:      manifest.Digest,
				Tag:         manifest.Tag,
				ContentType: manifest.ContentType,
			}
		} else {
			log.Debug("Image is up to date")
		}
	}

	return nil
}

// GetContainers returns all cached containers
func (s *Scanner) GetContainers() []*models.Container {
	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()

	containers := make([]*models.Container, 0, len(s.containers))
	for _, c := range s.containers {
		containers = append(containers, c)
	}
	return containers
}

// GetContainer returns a specific container by unique ID
func (s *Scanner) GetContainer(uniqueID string) *models.Container {
	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()
	return s.containers[uniqueID]
}

// GetContainersByHost returns containers for a specific host
func (s *Scanner) GetContainersByHost(hostName string) []*models.Container {
	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()

	var containers []*models.Container
	for _, c := range s.containers {
		if c.HostName == hostName {
			containers = append(containers, c)
		}
	}
	return containers
}

// GetContainersWithUpdates returns containers that have updates available
func (s *Scanner) GetContainersWithUpdates() []*models.Container {
	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()

	var containers []*models.Container
	for _, c := range s.containers {
		if c.UpdateAvailable {
			containers = append(containers, c)
		}
	}
	return containers
}

// GetStats returns container statistics
func (s *Scanner) GetStats() *models.ContainerStats {
	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()

	stats := &models.ContainerStats{}
	for _, c := range s.containers {
		stats.TotalContainers++
		if c.IsUpdateEnabled() {
			stats.EnabledContainers++
		}
		if c.UpdateAvailable {
			stats.UpdatesAvailable++
		}
		if c.IsAutoUpdate() {
			stats.AutoUpdateEnabled++
		}
		if c.IsNotifyOnly() {
			stats.NotifyOnly++
		}
		if c.IsManual() {
			stats.ManualOnly++
		}
	}
	return stats
}

// LastScanTime returns the time of the last scan
func (s *Scanner) LastScanTime() time.Time {
	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()
	return s.lastScan
}

// Helper functions

func convertPorts(ports []docker.PortBinding) []models.PortBinding {
	result := make([]models.PortBinding, len(ports))
	for i, p := range ports {
		result[i] = models.PortBinding{
			ContainerPort: p.ContainerPort,
			HostPort:      p.HostPort,
			HostIP:        p.HostIP,
			Protocol:      p.Protocol,
		}
	}
	return result
}

func convertMounts(mounts []docker.MountInfo) []models.MountInfo {
	result := make([]models.MountInfo, len(mounts))
	for i, m := range mounts {
		result[i] = models.MountInfo{
			Type:        m.Type,
			Source:      m.Source,
			Destination: m.Destination,
			Mode:        m.Mode,
			RW:          m.RW,
		}
	}
	return result
}

func truncateDigest(digest string) string {
	if len(digest) > 19 {
		return digest[:19] + "..."
	}
	return digest
}
