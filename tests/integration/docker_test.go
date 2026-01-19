// +build integration

package integration

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/docker-automation/dockup/internal/config"
	"github.com/docker-automation/dockup/internal/docker"
)

func TestDockerClientConnection(t *testing.T) {
	// Skip if Docker socket doesn't exist
	if _, err := os.Stat("/var/run/docker.sock"); os.IsNotExist(err) {
		t.Skip("Docker socket not available")
	}

	hostCfg := &config.HostConfig{
		Name: "test",
		Type: "socket",
		Path: "/var/run/docker.sock",
	}

	client, err := docker.NewClient(hostCfg)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := client.Ping(ctx); err != nil {
		t.Fatalf("failed to ping Docker: %v", err)
	}
}

func TestListContainers(t *testing.T) {
	// Skip if Docker socket doesn't exist
	if _, err := os.Stat("/var/run/docker.sock"); os.IsNotExist(err) {
		t.Skip("Docker socket not available")
	}

	hostCfg := &config.HostConfig{
		Name: "test",
		Type: "socket",
		Path: "/var/run/docker.sock",
	}

	client, err := docker.NewClient(hostCfg)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	containers, err := client.ListContainers(ctx)
	if err != nil {
		t.Fatalf("failed to list containers: %v", err)
	}

	t.Logf("Found %d running containers", len(containers))

	for _, c := range containers {
		t.Logf("  - %s (%s)", c.Name, c.Image)
	}
}

func TestImageInspect(t *testing.T) {
	// Skip if Docker socket doesn't exist
	if _, err := os.Stat("/var/run/docker.sock"); os.IsNotExist(err) {
		t.Skip("Docker socket not available")
	}

	hostCfg := &config.HostConfig{
		Name: "test",
		Type: "socket",
		Path: "/var/run/docker.sock",
	}

	client, err := docker.NewClient(hostCfg)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// List containers to find an image to inspect
	containers, err := client.ListContainers(ctx)
	if err != nil {
		t.Fatalf("failed to list containers: %v", err)
	}

	if len(containers) == 0 {
		t.Skip("No containers running")
	}

	// Inspect the first container's image
	imageInfo, err := client.GetImage(ctx, containers[0].ImageID)
	if err != nil {
		t.Fatalf("failed to get image: %v", err)
	}

	t.Logf("Image ID: %s", imageInfo.ID)
	t.Logf("Repo Tags: %v", imageInfo.RepoTags)
	t.Logf("Repo Digests: %v", imageInfo.RepoDigests)
}
