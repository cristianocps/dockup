// Package agent provides the remote agent for multi-host support.
package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/docker-automation/dockup/internal/config"
	"github.com/docker-automation/dockup/internal/docker"
	"github.com/docker-automation/dockup/internal/models"
	"github.com/docker-automation/dockup/internal/scanner"
)

// Agent represents a remote agent that runs on a Docker host
type Agent struct {
	id           string
	hostName     string
	client       *docker.Client
	scanner      *scanner.Scanner
	labelParser  *config.LabelParser
	log          *logrus.Logger
	
	// Agent state
	mu           sync.RWMutex
	status       AgentStatus
	lastHeartbeat time.Time
	containers   []*models.Container
}

// AgentStatus represents the status of an agent
type AgentStatus string

const (
	AgentStatusOnline      AgentStatus = "online"
	AgentStatusOffline     AgentStatus = "offline"
	AgentStatusConnecting  AgentStatus = "connecting"
	AgentStatusError       AgentStatus = "error"
)

// AgentInfo contains information about an agent
type AgentInfo struct {
	ID             string      `json:"id"`
	HostName       string      `json:"host_name"`
	Status         AgentStatus `json:"status"`
	LastHeartbeat  time.Time   `json:"last_heartbeat"`
	ContainerCount int         `json:"container_count"`
	Version        string      `json:"version"`
	Uptime         time.Duration `json:"uptime"`
}

// NewAgent creates a new agent
func NewAgent(
	id string,
	hostCfg *config.HostConfig,
	labelParser *config.LabelParser,
	log *logrus.Logger,
) (*Agent, error) {
	client, err := docker.NewClient(hostCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create Docker client: %w", err)
	}

	return &Agent{
		id:          id,
		hostName:    hostCfg.Name,
		client:      client,
		labelParser: labelParser,
		log:         log,
		status:      AgentStatusConnecting,
	}, nil
}

// Start starts the agent
func (a *Agent) Start(ctx context.Context) error {
	a.log.WithField("agent", a.id).Info("Starting agent")

	// Test connection
	if err := a.client.Ping(ctx); err != nil {
		a.setStatus(AgentStatusError)
		return fmt.Errorf("failed to connect to Docker: %w", err)
	}

	a.setStatus(AgentStatusOnline)
	a.lastHeartbeat = time.Now()

	// Start heartbeat
	go a.heartbeatLoop(ctx)

	return nil
}

// Stop stops the agent
func (a *Agent) Stop() error {
	a.log.WithField("agent", a.id).Info("Stopping agent")
	a.setStatus(AgentStatusOffline)
	return a.client.Close()
}

// heartbeatLoop sends periodic heartbeats
func (a *Agent) heartbeatLoop(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := a.client.Ping(ctx); err != nil {
				a.log.WithField("agent", a.id).Warnf("Heartbeat failed: %v", err)
				a.setStatus(AgentStatusError)
			} else {
				a.setStatus(AgentStatusOnline)
				a.mu.Lock()
				a.lastHeartbeat = time.Now()
				a.mu.Unlock()
			}
		}
	}
}

// setStatus sets the agent status
func (a *Agent) setStatus(status AgentStatus) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.status = status
}

// GetInfo returns agent information
func (a *Agent) GetInfo() *AgentInfo {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return &AgentInfo{
		ID:             a.id,
		HostName:       a.hostName,
		Status:         a.status,
		LastHeartbeat:  a.lastHeartbeat,
		ContainerCount: len(a.containers),
		Version:        "1.0.0",
	}
}

// GetContainers returns the containers on this agent
func (a *Agent) GetContainers(ctx context.Context) ([]*models.Container, error) {
	containers, err := a.client.ListContainers(ctx)
	if err != nil {
		return nil, err
	}

	var result []*models.Container
	for _, c := range containers {
		labels, _ := a.labelParser.Parse(c.Labels)
		container := &models.Container{
			ID:        c.ID,
			Name:      c.Name,
			HostName:  a.hostName,
			Image:     c.Image,
			ImageID:   c.ImageID,
			Status:    c.Status,
			State:     c.State,
			Created:   c.Created,
			Labels:    c.Labels,
			Config:    labels,
			Networks:  c.Networks,
			Env:       c.Env,
		}
		result = append(result, container)
	}

	a.mu.Lock()
	a.containers = result
	a.mu.Unlock()

	return result, nil
}

// GetClient returns the Docker client
func (a *Agent) GetClient() *docker.Client {
	return a.client
}

// AgentServer provides an HTTP API for agents
type AgentServer struct {
	agent  *Agent
	log    *logrus.Logger
	server *http.Server
}

// NewAgentServer creates a new agent server
func NewAgentServer(agent *Agent, addr string, log *logrus.Logger) *AgentServer {
	s := &AgentServer{
		agent: agent,
		log:   log,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.healthHandler)
	mux.HandleFunc("/info", s.infoHandler)
	mux.HandleFunc("/containers", s.containersHandler)

	s.server = &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	return s
}

// Start starts the agent server
func (s *AgentServer) Start() error {
	s.log.Infof("Agent server listening on %s", s.server.Addr)
	return s.server.ListenAndServe()
}

// Stop stops the agent server
func (s *AgentServer) Stop(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

func (s *AgentServer) healthHandler(w http.ResponseWriter, r *http.Request) {
	info := s.agent.GetInfo()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": info.Status,
		"agent":  info.ID,
	})
}

func (s *AgentServer) infoHandler(w http.ResponseWriter, r *http.Request) {
	info := s.agent.GetInfo()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}

func (s *AgentServer) containersHandler(w http.ResponseWriter, r *http.Request) {
	containers, err := s.agent.GetContainers(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(containers)
}
