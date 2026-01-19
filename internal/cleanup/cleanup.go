// Package cleanup provides image cleanup functionality.
package cleanup

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
	"github.com/sirupsen/logrus"

	"github.com/docker-automation/dockup/internal/docker"
)

// Cleaner handles cleanup of old Docker images
type Cleaner struct {
	dockerClients map[string]*docker.Client
	log           *logrus.Logger

	// Configuration
	keepImages int           // Number of old images to keep per repository
	maxAge     time.Duration // Maximum age of unused images
	dryRun     bool          // If true, only log what would be deleted
}

// NewCleaner creates a new cleaner
func NewCleaner(dockerClients map[string]*docker.Client, log *logrus.Logger) *Cleaner {
	return &Cleaner{
		dockerClients: dockerClients,
		log:           log,
		keepImages:    2,
		maxAge:        7 * 24 * time.Hour,
	}
}

// SetKeepImages sets the number of old images to keep
func (c *Cleaner) SetKeepImages(count int) {
	c.keepImages = count
}

// SetMaxAge sets the maximum age for unused images
func (c *Cleaner) SetMaxAge(age time.Duration) {
	c.maxAge = age
}

// SetDryRun enables or disables dry run mode
func (c *Cleaner) SetDryRun(dryRun bool) {
	c.dryRun = dryRun
}

// CleanupResult represents the result of a cleanup operation
type CleanupResult struct {
	Host           string        `json:"host"`
	ImagesRemoved  int           `json:"images_removed"`
	SpaceReclaimed int64         `json:"space_reclaimed"`
	Errors         []string      `json:"errors,omitempty"`
	Duration       time.Duration `json:"duration"`
}

// CleanupAll cleans up all hosts
func (c *Cleaner) CleanupAll(ctx context.Context) []*CleanupResult {
	var results []*CleanupResult

	for hostName, client := range c.dockerClients {
		result := c.cleanupHost(ctx, hostName, client)
		results = append(results, result)
	}

	return results
}

// imageInfo contains image information for cleanup
type imageInfo struct {
	ID      string
	Tag     string
	Created time.Time
	Size    int64
	InUse   bool
}

// cleanupHost cleans up a single host
func (c *Cleaner) cleanupHost(ctx context.Context, hostName string, client *docker.Client) *CleanupResult {
	startTime := time.Now()
	result := &CleanupResult{
		Host: hostName,
	}

	log := c.log.WithField("host", hostName)
	log.Info("Starting image cleanup")

	// Get all images
	rawClient := client.GetRawClient()
	images, err := rawClient.ImageList(ctx, image.ListOptions{All: true})
	if err != nil {
		result.Errors = append(result.Errors, err.Error())
		return result
	}

	// Get running containers to identify images in use
	containers, err := client.ListContainers(ctx)
	if err != nil {
		result.Errors = append(result.Errors, err.Error())
		return result
	}

	imagesInUse := make(map[string]bool)
	for _, container := range containers {
		imagesInUse[container.ImageID] = true
	}

	// Group images by repository
	repoImages := make(map[string][]imageInfo)
	for _, img := range images {
		for _, tag := range img.RepoTags {
			repo := getRepository(tag)
			repoImages[repo] = append(repoImages[repo], imageInfo{
				ID:      img.ID,
				Tag:     tag,
				Created: time.Unix(img.Created, 0),
				Size:    img.Size,
				InUse:   imagesInUse[img.ID],
			})
		}
	}

	// Clean up old images
	for repo, imgs := range repoImages {
		// Sort by creation time (newest first)
		sortImagesByDate(imgs)

		// Skip the newest N images
		for i, img := range imgs {
			if i < c.keepImages {
				continue // Keep this image
			}

			if img.InUse {
				continue // Image is in use
			}

			// Check age
			age := time.Since(img.Created)
			if age < c.maxAge {
				continue // Image is too new
			}

			log.WithFields(logrus.Fields{
				"image": img.Tag,
				"age":   age,
				"size":  img.Size,
			}).Info("Removing old image")

			if !c.dryRun {
				if err := client.RemoveImage(ctx, img.ID, false); err != nil {
					result.Errors = append(result.Errors, err.Error())
					continue
				}
			}

			result.ImagesRemoved++
			result.SpaceReclaimed += img.Size
		}

		_ = repo // Suppress unused warning
	}

	// Also clean up dangling images
	danglingResult := c.cleanupDangling(ctx, client, imagesInUse)
	result.ImagesRemoved += danglingResult.ImagesRemoved
	result.SpaceReclaimed += danglingResult.SpaceReclaimed
	result.Errors = append(result.Errors, danglingResult.Errors...)

	result.Duration = time.Since(startTime)

	log.WithFields(logrus.Fields{
		"removed":   result.ImagesRemoved,
		"reclaimed": formatBytes(result.SpaceReclaimed),
		"duration":  result.Duration,
	}).Info("Cleanup completed")

	return result
}

// cleanupDangling removes dangling images (images with no tags)
func (c *Cleaner) cleanupDangling(ctx context.Context, client *docker.Client, imagesInUse map[string]bool) *CleanupResult {
	result := &CleanupResult{}

	rawClient := client.GetRawClient()
	images, err := rawClient.ImageList(ctx, image.ListOptions{
		Filters: filters.NewArgs(filters.Arg("dangling", "true")),
	})
	if err != nil {
		result.Errors = append(result.Errors, err.Error())
		return result
	}

	for _, img := range images {
		if imagesInUse[img.ID] {
			continue
		}

		c.log.WithField("image", img.ID[:12]).Debug("Removing dangling image")

		if !c.dryRun {
			if err := client.RemoveImage(ctx, img.ID, false); err != nil {
				result.Errors = append(result.Errors, err.Error())
				continue
			}
		}

		result.ImagesRemoved++
		result.SpaceReclaimed += img.Size
	}

	return result
}

// getRepository extracts the repository name from an image tag
func getRepository(tag string) string {
	parts := strings.Split(tag, ":")
	return parts[0]
}

// sortImagesByDate sorts images by creation date (newest first)
func sortImagesByDate(images []imageInfo) {
	sort.Slice(images, func(i, j int) bool {
		return images[i].Created.After(images[j].Created)
	})
}

// formatBytes formats bytes as a human-readable string
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
