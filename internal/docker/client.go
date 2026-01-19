// Package docker provides a Docker client wrapper for container operations.
package docker

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/registry"
	"github.com/docker/docker/client"
	"github.com/sirupsen/logrus"

	"github.com/docker-automation/dockup/internal/config"
)

// Client wraps the Docker client with additional functionality
type Client struct {
	cli     *client.Client
	hostCfg *config.HostConfig
	log     *logrus.Entry
}

// NewClient creates a new Docker client from host configuration
func NewClient(hostCfg *config.HostConfig) (*Client, error) {
	var opts []client.Opt

	switch hostCfg.Type {
	case "socket":
		opts = append(opts, client.WithHost("unix://"+hostCfg.Path))
	case "tcp":
		opts = append(opts, client.WithHost(hostCfg.Address))
		if hostCfg.TLS {
			opts = append(opts, client.WithTLSClientConfig(
				hostCfg.CertDir+"/ca.pem",
				hostCfg.CertDir+"/cert.pem",
				hostCfg.CertDir+"/key.pem",
			))
		}
	default:
		return nil, fmt.Errorf("unsupported host type: %s", hostCfg.Type)
	}

	opts = append(opts, client.WithAPIVersionNegotiation())

	cli, err := client.NewClientWithOpts(opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create Docker client: %w", err)
	}

	return &Client{
		cli:     cli,
		hostCfg: hostCfg,
		log:     logrus.WithField("host", hostCfg.Name),
	}, nil
}

// Close closes the Docker client
func (c *Client) Close() error {
	return c.cli.Close()
}

// Ping checks if the Docker daemon is accessible
func (c *Client) Ping(ctx context.Context) error {
	_, err := c.cli.Ping(ctx)
	return err
}

// HostName returns the name of the connected host
func (c *Client) HostName() string {
	return c.hostCfg.Name
}

// ContainerInfo contains information about a container
type ContainerInfo struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Image      string            `json:"image"`
	ImageID    string            `json:"image_id"`
	Status     string            `json:"status"`
	State      string            `json:"state"`
	Created    time.Time         `json:"created"`
	Labels     map[string]string `json:"labels"`
	Ports      []PortBinding     `json:"ports"`
	Mounts     []MountInfo       `json:"mounts"`
	Networks   []string          `json:"networks"`
	Env        []string          `json:"env"`
	HostConfig *HostConfigInfo   `json:"host_config"`
	// Stack information for Docker Compose / Swarm
	Stack *StackInfo `json:"stack,omitempty"`
}

// StackInfo contains information about the container's stack/project
type StackInfo struct {
	Name        string `json:"name"`
	Service     string `json:"service"`
	ProjectDir  string `json:"project_dir,omitempty"`
	ConfigFiles string `json:"config_files,omitempty"`
	Type        string `json:"type"` // "compose" or "swarm"
}

// PortBinding represents a container port binding
type PortBinding struct {
	ContainerPort int    `json:"container_port"`
	HostPort      int    `json:"host_port"`
	HostIP        string `json:"host_ip"`
	Protocol      string `json:"protocol"`
}

// MountInfo represents a container mount
type MountInfo struct {
	Type        string `json:"type"`
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Mode        string `json:"mode"`
	RW          bool   `json:"rw"`
}

// HostConfigInfo contains host-specific container configuration
type HostConfigInfo struct {
	RestartPolicy string `json:"restart_policy"`
	NetworkMode   string `json:"network_mode"`
	Privileged    bool   `json:"privileged"`
}

// ListContainers returns all running containers
func (c *Client) ListContainers(ctx context.Context) ([]ContainerInfo, error) {
	return c.ListContainersWithOptions(ctx, false)
}

// ListAllContainers returns all containers including stopped ones
func (c *Client) ListAllContainers(ctx context.Context) ([]ContainerInfo, error) {
	return c.ListContainersWithOptions(ctx, true)
}

// ListContainersWithOptions returns containers based on options
func (c *Client) ListContainersWithOptions(ctx context.Context, all bool) ([]ContainerInfo, error) {
	containers, err := c.cli.ContainerList(ctx, container.ListOptions{All: all})
	if err != nil {
		return nil, fmt.Errorf("failed to list containers: %w", err)
	}

	var result []ContainerInfo
	for _, cnt := range containers {
		info, err := c.inspectContainer(ctx, cnt.ID)
		if err != nil {
			c.log.WithError(err).Warnf("Failed to inspect container %s", cnt.ID)
			continue
		}
		result = append(result, *info)
	}

	return result, nil
}

// GetContainer returns information about a specific container
func (c *Client) GetContainer(ctx context.Context, containerID string) (*ContainerInfo, error) {
	return c.inspectContainer(ctx, containerID)
}

// inspectContainer gets detailed container information
func (c *Client) inspectContainer(ctx context.Context, containerID string) (*ContainerInfo, error) {
	cnt, err := c.cli.ContainerInspect(ctx, containerID)
	if err != nil {
		return nil, fmt.Errorf("failed to inspect container: %w", err)
	}

	// Parse created time from string
	createdTime, _ := time.Parse(time.RFC3339Nano, cnt.Created)

	info := &ContainerInfo{
		ID:      cnt.ID,
		Name:    cnt.Name[1:], // Remove leading /
		Image:   cnt.Config.Image,
		ImageID: cnt.Image,
		Status:  cnt.State.Status,
		State:   cnt.State.Status,
		Created: createdTime,
		Labels:  cnt.Config.Labels,
		Env:     cnt.Config.Env,
	}

	// Parse port bindings
	for portProto, bindings := range cnt.NetworkSettings.Ports {
		port := portProto.Int()
		proto := portProto.Proto()
		for _, binding := range bindings {
			hostPort := 0
			if binding.HostPort != "" {
				fmt.Sscanf(binding.HostPort, "%d", &hostPort)
			}
			info.Ports = append(info.Ports, PortBinding{
				ContainerPort: port,
				HostPort:      hostPort,
				HostIP:        binding.HostIP,
				Protocol:      proto,
			})
		}
	}

	// Parse mounts
	for _, mount := range cnt.Mounts {
		info.Mounts = append(info.Mounts, MountInfo{
			Type:        string(mount.Type),
			Source:      mount.Source,
			Destination: mount.Destination,
			Mode:        mount.Mode,
			RW:          mount.RW,
		})
	}

	// Parse networks
	for name := range cnt.NetworkSettings.Networks {
		info.Networks = append(info.Networks, name)
	}

	// Parse host config
	if cnt.HostConfig != nil {
		info.HostConfig = &HostConfigInfo{
			NetworkMode: string(cnt.HostConfig.NetworkMode),
			Privileged:  cnt.HostConfig.Privileged,
		}
		if cnt.HostConfig.RestartPolicy.Name != "" {
			info.HostConfig.RestartPolicy = string(cnt.HostConfig.RestartPolicy.Name)
		}
	}

	// Parse stack information from labels
	info.Stack = c.parseStackInfo(cnt.Config.Labels)

	return info, nil
}

// parseStackInfo extracts stack/project information from container labels
func (c *Client) parseStackInfo(labels map[string]string) *StackInfo {
	// Check for Docker Compose labels
	if projectName, ok := labels["com.docker.compose.project"]; ok {
		stack := &StackInfo{
			Name: projectName,
			Type: "compose",
		}
		if service, ok := labels["com.docker.compose.service"]; ok {
			stack.Service = service
		}
		if projectDir, ok := labels["com.docker.compose.project.working_dir"]; ok {
			stack.ProjectDir = projectDir
		}
		if configFiles, ok := labels["com.docker.compose.project.config_files"]; ok {
			stack.ConfigFiles = configFiles
		}
		return stack
	}

	// Check for Docker Swarm labels
	if serviceName, ok := labels["com.docker.swarm.service.name"]; ok {
		stack := &StackInfo{
			Service: serviceName,
			Type:    "swarm",
		}
		// Extract stack name from service name (format: stack_service)
		if stackName, ok := labels["com.docker.stack.namespace"]; ok {
			stack.Name = stackName
		}
		return stack
	}

	return nil
}

// ImageInfo contains information about a Docker image
type ImageInfo struct {
	ID          string    `json:"id"`
	RepoTags    []string  `json:"repo_tags"`
	RepoDigests []string  `json:"repo_digests"`
	Created     time.Time `json:"created"`
	Size        int64     `json:"size"`
}

// GetImage returns information about a specific image
func (c *Client) GetImage(ctx context.Context, imageRef string) (*ImageInfo, error) {
	img, _, err := c.cli.ImageInspectWithRaw(ctx, imageRef)
	if err != nil {
		return nil, fmt.Errorf("failed to inspect image: %w", err)
	}

	created, _ := time.Parse(time.RFC3339Nano, img.Created)

	return &ImageInfo{
		ID:          img.ID,
		RepoTags:    img.RepoTags,
		RepoDigests: img.RepoDigests,
		Created:     created,
		Size:        img.Size,
	}, nil
}

// PullImage pulls an image from a registry
func (c *Client) PullImage(ctx context.Context, imageRef string, authConfig *registry.AuthConfig) error {
	opts := types.ImagePullOptions{}
	if authConfig != nil {
		encodedAuth, err := encodeAuthConfig(*authConfig)
		if err != nil {
			return fmt.Errorf("failed to encode auth config: %w", err)
		}
		opts.RegistryAuth = encodedAuth
	}

	c.log.Infof("Pulling image: %s", imageRef)

	reader, err := c.cli.ImagePull(ctx, imageRef, opts)
	if err != nil {
		return fmt.Errorf("failed to pull image: %w", err)
	}
	defer reader.Close()

	// Consume the output
	_, err = io.Copy(io.Discard, reader)
	if err != nil {
		return fmt.Errorf("failed to read pull output: %w", err)
	}

	c.log.Infof("Successfully pulled image: %s", imageRef)
	return nil
}

// StopContainer stops a running container
func (c *Client) StopContainer(ctx context.Context, containerID string, timeout *int) error {
	c.log.Infof("Stopping container: %s", containerID)

	stopOptions := container.StopOptions{}
	if timeout != nil {
		stopOptions.Timeout = timeout
	}

	err := c.cli.ContainerStop(ctx, containerID, stopOptions)
	if err != nil {
		return fmt.Errorf("failed to stop container: %w", err)
	}

	c.log.Infof("Successfully stopped container: %s", containerID)
	return nil
}

// RemoveContainer removes a container
func (c *Client) RemoveContainer(ctx context.Context, containerID string) error {
	c.log.Infof("Removing container: %s", containerID)

	err := c.cli.ContainerRemove(ctx, containerID, container.RemoveOptions{
		Force: true,
	})
	if err != nil {
		return fmt.Errorf("failed to remove container: %w", err)
	}

	c.log.Infof("Successfully removed container: %s", containerID)
	return nil
}

// StartContainer starts a container
func (c *Client) StartContainer(ctx context.Context, containerID string) error {
	c.log.Infof("Starting container: %s", containerID)

	err := c.cli.ContainerStart(ctx, containerID, container.StartOptions{})
	if err != nil {
		return fmt.Errorf("failed to start container: %w", err)
	}

	c.log.Infof("Successfully started container: %s", containerID)
	return nil
}

// CreateContainer creates a new container from configuration
func (c *Client) CreateContainer(ctx context.Context, name string, cfg *container.Config, hostCfg *container.HostConfig) (string, error) {
	c.log.Infof("Creating container: %s", name)

	resp, err := c.cli.ContainerCreate(ctx, cfg, hostCfg, nil, nil, name)
	if err != nil {
		return "", fmt.Errorf("failed to create container: %w", err)
	}

	c.log.Infof("Successfully created container: %s (ID: %s)", name, resp.ID)
	return resp.ID, nil
}

// RemoveImage removes an image
func (c *Client) RemoveImage(ctx context.Context, imageID string, force bool) error {
	c.log.Infof("Removing image: %s", imageID)

	_, err := c.cli.ImageRemove(ctx, imageID, types.ImageRemoveOptions{
		Force:         force,
		PruneChildren: true,
	})
	if err != nil {
		return fmt.Errorf("failed to remove image: %w", err)
	}

	c.log.Infof("Successfully removed image: %s", imageID)
	return nil
}

// ExecInContainer executes a command inside a container
func (c *Client) ExecInContainer(ctx context.Context, containerID string, cmd []string) (int, string, error) {
	c.log.Infof("Executing command in container %s: %v", containerID, cmd)

	execConfig := types.ExecConfig{
		Cmd:          cmd,
		AttachStdout: true,
		AttachStderr: true,
	}

	execResp, err := c.cli.ContainerExecCreate(ctx, containerID, execConfig)
	if err != nil {
		return -1, "", fmt.Errorf("failed to create exec: %w", err)
	}

	attachResp, err := c.cli.ContainerExecAttach(ctx, execResp.ID, types.ExecStartCheck{})
	if err != nil {
		return -1, "", fmt.Errorf("failed to attach exec: %w", err)
	}
	defer attachResp.Close()

	output, err := io.ReadAll(attachResp.Reader)
	if err != nil {
		return -1, "", fmt.Errorf("failed to read exec output: %w", err)
	}

	// Get exit code
	inspectResp, err := c.cli.ContainerExecInspect(ctx, execResp.ID)
	if err != nil {
		return -1, string(output), fmt.Errorf("failed to inspect exec: %w", err)
	}

	return inspectResp.ExitCode, string(output), nil
}

// HealthCheck performs a health check on a container endpoint
func (c *Client) HealthCheck(ctx context.Context, endpoint string, timeout time.Duration) error {
	httpClient := &http.Client{Timeout: timeout}

	resp, err := httpClient.Get(endpoint)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("health check returned status %d", resp.StatusCode)
	}

	return nil
}

// encodeAuthConfig encodes authentication configuration for Docker API
func encodeAuthConfig(authConfig registry.AuthConfig) (string, error) {
	jsonAuth, err := json.Marshal(authConfig)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(jsonAuth), nil
}

// GetRawClient returns the underlying Docker client for advanced operations
func (c *Client) GetRawClient() *client.Client {
	return c.cli
}

// ContainerLogs returns logs for a container
func (c *Client) ContainerLogs(ctx context.Context, containerID string, tail string, follow bool, since string) (io.ReadCloser, error) {
	options := container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     follow,
		Timestamps: true,
	}
	if tail != "" {
		options.Tail = tail
	}
	if since != "" {
		options.Since = since
	}

	return c.cli.ContainerLogs(ctx, containerID, options)
}

// ExecConfig contains configuration for container exec
type ExecConfig struct {
	Cmd          []string
	AttachStdin  bool
	AttachStdout bool
	AttachStderr bool
	Tty          bool
	Env          []string
	WorkingDir   string
}

// ExecSession represents an interactive exec session
type ExecSession struct {
	ID         string
	HijackResp types.HijackedResponse
}

// ExecCreate creates an exec instance in a container
func (c *Client) ExecCreate(ctx context.Context, containerID string, config ExecConfig) (string, error) {
	execCfg := types.ExecConfig{
		Cmd:          config.Cmd,
		AttachStdin:  config.AttachStdin,
		AttachStdout: config.AttachStdout,
		AttachStderr: config.AttachStderr,
		Tty:          config.Tty,
		Env:          config.Env,
		WorkingDir:   config.WorkingDir,
	}

	resp, err := c.cli.ContainerExecCreate(ctx, containerID, execCfg)
	if err != nil {
		return "", fmt.Errorf("failed to create exec: %w", err)
	}

	return resp.ID, nil
}

// ExecAttach attaches to an exec instance for interactive sessions
func (c *Client) ExecAttach(ctx context.Context, execID string, tty bool) (*ExecSession, error) {
	resp, err := c.cli.ContainerExecAttach(ctx, execID, types.ExecStartCheck{
		Tty: tty,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to attach exec: %w", err)
	}

	return &ExecSession{
		ID:         execID,
		HijackResp: resp,
	}, nil
}

// ExecResize resizes the TTY of an exec instance
func (c *Client) ExecResize(ctx context.Context, execID string, height, width uint) error {
	return c.cli.ContainerExecResize(ctx, execID, container.ResizeOptions{
		Height: height,
		Width:  width,
	})
}

// RestartContainer restarts a container
func (c *Client) RestartContainer(ctx context.Context, containerID string, timeout *int) error {
	c.log.Infof("Restarting container: %s", containerID)

	stopOptions := container.StopOptions{}
	if timeout != nil {
		stopOptions.Timeout = timeout
	}

	err := c.cli.ContainerRestart(ctx, containerID, stopOptions)
	if err != nil {
		return fmt.Errorf("failed to restart container: %w", err)
	}

	c.log.Infof("Successfully restarted container: %s", containerID)
	return nil
}
