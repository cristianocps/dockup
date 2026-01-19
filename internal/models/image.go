// Package models contains data models for images and manifests.
package models

import (
	"strings"
	"time"
)

// ImageReference represents a parsed Docker image reference
type ImageReference struct {
	// Full original reference string
	Full string `json:"full"`

	// Registry (e.g., "docker.io", "gcr.io", "registry.example.com")
	Registry string `json:"registry"`

	// Repository (e.g., "library/nginx", "myuser/myapp")
	Repository string `json:"repository"`

	// Tag (e.g., "latest", "1.2.3", "alpine")
	Tag string `json:"tag"`

	// Digest (e.g., "sha256:abc123...")
	Digest string `json:"digest"`
}

// ImageManifest represents image manifest information from a registry
type ImageManifest struct {
	// Digest is the content-addressable identifier
	Digest string `json:"digest"`

	// Tag is the image tag
	Tag string `json:"tag"`

	// Created is when the image was created
	Created time.Time `json:"created"`

	// Size is the compressed image size in bytes
	Size int64 `json:"size"`

	// Platform is the target platform (e.g., "linux/amd64")
	Platform string `json:"platform"`

	// ContentType is the manifest media type
	ContentType string `json:"content_type"`

	// Layers contains layer information
	Layers []ImageLayer `json:"layers,omitempty"`

	// Labels are image labels from the manifest
	Labels map[string]string `json:"labels,omitempty"`
}

// ImageLayer represents a single image layer
type ImageLayer struct {
	Digest    string `json:"digest"`
	Size      int64  `json:"size"`
	MediaType string `json:"media_type"`
}

// ImageComparison represents a comparison between current and new images
type ImageComparison struct {
	Container       string         `json:"container"`
	Host            string         `json:"host"`
	CurrentImage    *ImageManifest `json:"current_image"`
	NewImage        *ImageManifest `json:"new_image"`
	UpdateAvailable bool           `json:"update_available"`
	VersionType     VersionType    `json:"version_type"`
	CheckedAt       time.Time      `json:"checked_at"`
}

// VersionType represents the type of version change
type VersionType string

const (
	VersionTypeMajor VersionType = "major"
	VersionTypeMinor VersionType = "minor"
	VersionTypePatch VersionType = "patch"
	VersionTypeUnknown VersionType = "unknown"
)

// ParseImageReference parses a Docker image reference string
func ParseImageReference(imageRef string) *ImageReference {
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

	return ref
}

// FullName returns the full image name without tag or digest
func (r *ImageReference) FullName() string {
	if r.Registry == "docker.io" {
		return r.Repository
	}
	return r.Registry + "/" + r.Repository
}

// FullReference returns the complete image reference with tag or digest
func (r *ImageReference) FullReference() string {
	name := r.FullName()
	if r.Digest != "" {
		return name + "@" + r.Digest
	}
	return name + ":" + r.Tag
}

// IsOfficialImage returns true if this is an official Docker Hub image
func (r *ImageReference) IsOfficialImage() bool {
	return r.Registry == "docker.io" && !strings.Contains(r.Repository, "/")
}

// LibraryRepository returns the repository name prefixed with "library/" for official images
func (r *ImageReference) LibraryRepository() string {
	if r.IsOfficialImage() {
		return "library/" + r.Repository
	}
	return r.Repository
}

// IsSameImage returns true if two references point to the same image (ignoring tag/digest)
func (r *ImageReference) IsSameImage(other *ImageReference) bool {
	return r.Registry == other.Registry && r.Repository == other.Repository
}

// ImageVersion represents a parsed semantic version from an image tag
type ImageVersion struct {
	Original string `json:"original"`
	Major    int    `json:"major"`
	Minor    int    `json:"minor"`
	Patch    int    `json:"patch"`
	Prerelease string `json:"prerelease,omitempty"`
	Build    string `json:"build,omitempty"`
	IsValid  bool   `json:"is_valid"`
}

// ImageTagList represents a list of tags for an image
type ImageTagList struct {
	Repository string   `json:"repository"`
	Tags       []string `json:"tags"`
	FetchedAt  time.Time `json:"fetched_at"`
}

// ImagePullProgress represents the progress of an image pull operation
type ImagePullProgress struct {
	Status         string `json:"status"`
	ID             string `json:"id"`
	Progress       string `json:"progress"`
	ProgressDetail struct {
		Current int64 `json:"current"`
		Total   int64 `json:"total"`
	} `json:"progressDetail"`
}

// ImagePullResult represents the result of an image pull operation
type ImagePullResult struct {
	ImageRef  string    `json:"image_ref"`
	Digest    string    `json:"digest"`
	Size      int64     `json:"size"`
	PulledAt  time.Time `json:"pulled_at"`
	Duration  time.Duration `json:"duration"`
	Success   bool      `json:"success"`
	Error     string    `json:"error,omitempty"`
}
