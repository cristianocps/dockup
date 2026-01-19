// Package registry provides interfaces and implementations for Docker registries.
package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/docker-automation/dockup/internal/config"
)

// ImageReference represents a parsed image reference
type ImageReference struct {
	Registry   string `json:"registry"`
	Repository string `json:"repository"`
	Tag        string `json:"tag"`
	Digest     string `json:"digest"`
	Full       string `json:"full"`
}

// ImageManifest represents image manifest information from a registry
type ImageManifest struct {
	Digest      string    `json:"digest"`
	Tag         string    `json:"tag"`
	Created     time.Time `json:"created"`
	Size        int64     `json:"size"`
	Platform    string    `json:"platform"`
	ContentType string    `json:"content_type"`
}

// TagList represents a list of tags for an image
type TagList struct {
	Name string   `json:"name"`
	Tags []string `json:"tags"`
}

// Registry interface defines methods for interacting with container registries
type Registry interface {
	// Name returns the registry name
	Name() string

	// GetManifest retrieves the manifest for an image tag or digest
	GetManifest(ctx context.Context, repository, reference string) (*ImageManifest, error)

	// ListTags lists all tags for a repository
	ListTags(ctx context.Context, repository string) (*TagList, error)

	// GetLatestTag returns the latest tag for a repository
	GetLatestTag(ctx context.Context, repository string) (string, error)

	// HasNewVersion checks if there's a newer version available
	HasNewVersion(ctx context.Context, repository, currentDigest string) (bool, *ImageManifest, error)
}

// BaseRegistry provides common functionality for registry implementations
type BaseRegistry struct {
	name       string
	url        string
	authConfig *config.AuthConfig
	httpClient *http.Client
}

// NewBaseRegistry creates a new base registry
func NewBaseRegistry(name, url string, authConfig *config.AuthConfig) *BaseRegistry {
	return &BaseRegistry{
		name:       name,
		url:        url,
		authConfig: authConfig,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Name returns the registry name
func (r *BaseRegistry) Name() string {
	return r.name
}

// DockerHubRegistry implements the Registry interface for Docker Hub
type DockerHubRegistry struct {
	*BaseRegistry
	token string
}

// NewDockerHubRegistry creates a new Docker Hub registry client
func NewDockerHubRegistry(cfg *config.RegistryConfig) *DockerHubRegistry {
	return &DockerHubRegistry{
		BaseRegistry: NewBaseRegistry(cfg.Name, "https://registry-1.docker.io", &cfg.Auth),
	}
}

// authenticate gets an authentication token from Docker Hub
func (r *DockerHubRegistry) authenticate(ctx context.Context, repository string) error {
	authURL := fmt.Sprintf("https://auth.docker.io/token?service=registry.docker.io&scope=repository:%s:pull", repository)

	req, err := http.NewRequestWithContext(ctx, "GET", authURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create auth request: %w", err)
	}

	if r.authConfig != nil && r.authConfig.Username != "" {
		req.SetBasicAuth(r.authConfig.Username, r.authConfig.Password)
	}

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to authenticate: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("authentication failed with status %d", resp.StatusCode)
	}

	var tokenResp struct {
		Token       string `json:"token"`
		AccessToken string `json:"access_token"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return fmt.Errorf("failed to decode auth response: %w", err)
	}

	r.token = tokenResp.Token
	if r.token == "" {
		r.token = tokenResp.AccessToken
	}

	return nil
}

// GetManifest retrieves the manifest for an image tag or digest
func (r *DockerHubRegistry) GetManifest(ctx context.Context, repository, reference string) (*ImageManifest, error) {
	// Add library/ prefix for official images
	if !strings.Contains(repository, "/") {
		repository = "library/" + repository
	}

	if err := r.authenticate(ctx, repository); err != nil {
		return nil, err
	}

	manifestURL := fmt.Sprintf("%s/v2/%s/manifests/%s", r.url, repository, reference)

	req, err := http.NewRequestWithContext(ctx, "GET", manifestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create manifest request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+r.token)
	req.Header.Set("Accept", "application/vnd.docker.distribution.manifest.v2+json")
	req.Header.Add("Accept", "application/vnd.oci.image.manifest.v1+json")
	req.Header.Add("Accept", "application/vnd.docker.distribution.manifest.list.v2+json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get manifest: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("manifest not found for %s:%s", repository, reference)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get manifest: status %d, body: %s", resp.StatusCode, string(body))
	}

	digest := resp.Header.Get("Docker-Content-Digest")
	contentType := resp.Header.Get("Content-Type")

	return &ImageManifest{
		Digest:      digest,
		Tag:         reference,
		ContentType: contentType,
	}, nil
}

// ListTags lists all tags for a repository
func (r *DockerHubRegistry) ListTags(ctx context.Context, repository string) (*TagList, error) {
	// Add library/ prefix for official images
	if !strings.Contains(repository, "/") {
		repository = "library/" + repository
	}

	if err := r.authenticate(ctx, repository); err != nil {
		return nil, err
	}

	tagsURL := fmt.Sprintf("%s/v2/%s/tags/list", r.url, repository)

	req, err := http.NewRequestWithContext(ctx, "GET", tagsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create tags request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+r.token)

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to list tags: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to list tags: status %d", resp.StatusCode)
	}

	var tagList TagList
	if err := json.NewDecoder(resp.Body).Decode(&tagList); err != nil {
		return nil, fmt.Errorf("failed to decode tags response: %w", err)
	}

	return &tagList, nil
}

// GetLatestTag returns the "latest" tag for a repository
func (r *DockerHubRegistry) GetLatestTag(ctx context.Context, repository string) (string, error) {
	manifest, err := r.GetManifest(ctx, repository, "latest")
	if err != nil {
		return "", err
	}
	return manifest.Digest, nil
}

// HasNewVersion checks if there's a newer version available
func (r *DockerHubRegistry) HasNewVersion(ctx context.Context, repository, currentDigest string) (bool, *ImageManifest, error) {
	manifest, err := r.GetManifest(ctx, repository, "latest")
	if err != nil {
		return false, nil, err
	}

	if manifest.Digest != currentDigest {
		return true, manifest, nil
	}

	return false, nil, nil
}

// PrivateRegistry implements the Registry interface for private registries
type PrivateRegistry struct {
	*BaseRegistry
}

// NewPrivateRegistry creates a new private registry client
func NewPrivateRegistry(cfg *config.RegistryConfig) *PrivateRegistry {
	return &PrivateRegistry{
		BaseRegistry: NewBaseRegistry(cfg.Name, cfg.URL, &cfg.Auth),
	}
}

// GetManifest retrieves the manifest for an image tag or digest
func (r *PrivateRegistry) GetManifest(ctx context.Context, repository, reference string) (*ImageManifest, error) {
	manifestURL := fmt.Sprintf("%s/v2/%s/manifests/%s", r.url, repository, reference)

	req, err := http.NewRequestWithContext(ctx, "GET", manifestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create manifest request: %w", err)
	}

	if r.authConfig != nil && r.authConfig.Username != "" {
		req.SetBasicAuth(r.authConfig.Username, r.authConfig.Password)
	} else if r.authConfig != nil && r.authConfig.Token != "" {
		req.Header.Set("Authorization", "Bearer "+r.authConfig.Token)
	}

	req.Header.Set("Accept", "application/vnd.docker.distribution.manifest.v2+json")
	req.Header.Add("Accept", "application/vnd.oci.image.manifest.v1+json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get manifest: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("manifest not found for %s:%s", repository, reference)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get manifest: status %d", resp.StatusCode)
	}

	digest := resp.Header.Get("Docker-Content-Digest")
	contentType := resp.Header.Get("Content-Type")

	return &ImageManifest{
		Digest:      digest,
		Tag:         reference,
		ContentType: contentType,
	}, nil
}

// ListTags lists all tags for a repository
func (r *PrivateRegistry) ListTags(ctx context.Context, repository string) (*TagList, error) {
	tagsURL := fmt.Sprintf("%s/v2/%s/tags/list", r.url, repository)

	req, err := http.NewRequestWithContext(ctx, "GET", tagsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create tags request: %w", err)
	}

	if r.authConfig != nil && r.authConfig.Username != "" {
		req.SetBasicAuth(r.authConfig.Username, r.authConfig.Password)
	} else if r.authConfig != nil && r.authConfig.Token != "" {
		req.Header.Set("Authorization", "Bearer "+r.authConfig.Token)
	}

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to list tags: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to list tags: status %d", resp.StatusCode)
	}

	var tagList TagList
	if err := json.NewDecoder(resp.Body).Decode(&tagList); err != nil {
		return nil, fmt.Errorf("failed to decode tags response: %w", err)
	}

	return &tagList, nil
}

// GetLatestTag returns the "latest" tag for a repository
func (r *PrivateRegistry) GetLatestTag(ctx context.Context, repository string) (string, error) {
	manifest, err := r.GetManifest(ctx, repository, "latest")
	if err != nil {
		return "", err
	}
	return manifest.Digest, nil
}

// HasNewVersion checks if there's a newer version available
func (r *PrivateRegistry) HasNewVersion(ctx context.Context, repository, currentDigest string) (bool, *ImageManifest, error) {
	manifest, err := r.GetManifest(ctx, repository, "latest")
	if err != nil {
		return false, nil, err
	}

	if manifest.Digest != currentDigest {
		return true, manifest, nil
	}

	return false, nil, nil
}

// ParseImageReference parses an image reference string into its components
func ParseImageReference(imageRef string) (*ImageReference, error) {
	ref := &ImageReference{
		Full:     imageRef,
		Registry: "docker.io",
		Tag:      "latest",
	}

	// Check for digest
	if idx := strings.Index(imageRef, "@"); idx != -1 {
		ref.Digest = imageRef[idx+1:]
		imageRef = imageRef[:idx]
	}

	// Check for tag
	if idx := strings.LastIndex(imageRef, ":"); idx != -1 {
		// Make sure it's not a port in the registry URL
		slashIdx := strings.LastIndex(imageRef, "/")
		if slashIdx < idx {
			ref.Tag = imageRef[idx+1:]
			imageRef = imageRef[:idx]
		}
	}

	// Parse registry and repository
	parts := strings.SplitN(imageRef, "/", 2)
	if len(parts) == 1 {
		// Official image (e.g., "nginx")
		ref.Repository = parts[0]
	} else if strings.Contains(parts[0], ".") || strings.Contains(parts[0], ":") || parts[0] == "localhost" {
		// Custom registry (e.g., "gcr.io/project/image")
		ref.Registry = parts[0]
		ref.Repository = parts[1]
	} else {
		// Docker Hub user image (e.g., "user/image")
		ref.Repository = imageRef
	}

	return ref, nil
}

// NewRegistry creates a registry client based on configuration
func NewRegistry(cfg *config.RegistryConfig) (Registry, error) {
	switch cfg.Type {
	case "dockerhub":
		return NewDockerHubRegistry(cfg), nil
	case "private":
		return NewPrivateRegistry(cfg), nil
	default:
		return nil, fmt.Errorf("unsupported registry type: %s", cfg.Type)
	}
}

// Manager manages multiple registry clients
type Manager struct {
	registries map[string]Registry
	defaultReg Registry
}

// NewManager creates a new registry manager
func NewManager(configs []config.RegistryConfig) (*Manager, error) {
	m := &Manager{
		registries: make(map[string]Registry),
	}

	for _, cfg := range configs {
		reg, err := NewRegistry(&cfg)
		if err != nil {
			return nil, fmt.Errorf("failed to create registry %s: %w", cfg.Name, err)
		}
		m.registries[cfg.Name] = reg
		if m.defaultReg == nil {
			m.defaultReg = reg
		}
	}

	// Add default Docker Hub registry if not configured
	if _, ok := m.registries["dockerhub"]; !ok {
		m.registries["dockerhub"] = NewDockerHubRegistry(&config.RegistryConfig{
			Name: "dockerhub",
			Type: "dockerhub",
		})
		if m.defaultReg == nil {
			m.defaultReg = m.registries["dockerhub"]
		}
	}

	return m, nil
}

// GetRegistry returns a registry by name
func (m *Manager) GetRegistry(name string) (Registry, bool) {
	reg, ok := m.registries[name]
	return reg, ok
}

// GetDefault returns the default registry
func (m *Manager) GetDefault() Registry {
	return m.defaultReg
}

// GetRegistryForImage returns the appropriate registry for an image reference
func (m *Manager) GetRegistryForImage(imageRef *ImageReference) Registry {
	// For Docker Hub images, use the dockerhub registry
	if imageRef.Registry == "docker.io" {
		if dhReg, ok := m.registries["dockerhub"]; ok {
			return dhReg
		}
	}

	// Check for matching registry by name
	for name, reg := range m.registries {
		if name == imageRef.Registry {
			return reg
		}
	}

	return m.defaultReg
}
