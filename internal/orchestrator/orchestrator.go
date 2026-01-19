// Package orchestrator provides the central orchestrator for multi-host management.
package orchestrator

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/docker-automation/dockup/internal/agent"
	"github.com/docker-automation/dockup/internal/config"
	"github.com/docker-automation/dockup/internal/models"
	"github.com/docker-automation/dockup/internal/notifier"
	"github.com/docker-automation/dockup/internal/policy"
	"github.com/docker-automation/dockup/internal/updater"
	"github.com/docker-automation/dockup/pkg/registry"
)

// Orchestrator coordinates updates across multiple hosts
type Orchestrator struct {
	config       *config.Config
	agents       map[string]*agent.Agent
	regManager   *registry.Manager
	policyEngine *policy.Engine
	updater      *updater.Updater
	notifier     *notifier.Manager
	log          *logrus.Logger

	mu           sync.RWMutex
	containers   map[string]*models.Container
	lastScan     time.Time
}

// NewOrchestrator creates a new orchestrator
func NewOrchestrator(
	cfg *config.Config,
	agents map[string]*agent.Agent,
	regManager *registry.Manager,
	policyEngine *policy.Engine,
	upd *updater.Updater,
	notif *notifier.Manager,
	log *logrus.Logger,
) *Orchestrator {
	return &Orchestrator{
		config:       cfg,
		agents:       agents,
		regManager:   regManager,
		policyEngine: policyEngine,
		updater:      upd,
		notifier:     notif,
		log:          log,
		containers:   make(map[string]*models.Container),
	}
}

// Start starts the orchestrator
func (o *Orchestrator) Start(ctx context.Context) error {
	o.log.Info("Starting orchestrator")

	// Start all agents
	for name, ag := range o.agents {
		if err := ag.Start(ctx); err != nil {
			o.log.Warnf("Failed to start agent %s: %v", name, err)
		}
	}

	// Run initial scan
	o.scan(ctx)

	// Start periodic scanning
	go o.runLoop(ctx)

	return nil
}

// Stop stops the orchestrator
func (o *Orchestrator) Stop() error {
	o.log.Info("Stopping orchestrator")

	for name, ag := range o.agents {
		if err := ag.Stop(); err != nil {
			o.log.Warnf("Failed to stop agent %s: %v", name, err)
		}
	}

	return nil
}

// runLoop runs the main orchestrator loop
func (o *Orchestrator) runLoop(ctx context.Context) {
	ticker := time.NewTicker(o.config.UpdateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			o.scan(ctx)
			o.processUpdates(ctx)
		}
	}
}

// scan scans all agents for containers
func (o *Orchestrator) scan(ctx context.Context) {
	o.log.Debug("Starting orchestrator scan")

	var wg sync.WaitGroup
	results := make(chan []*models.Container, len(o.agents))
	errors := make(chan error, len(o.agents))

	for _, ag := range o.agents {
		wg.Add(1)
		go func(a *agent.Agent) {
			defer wg.Done()

			containers, err := a.GetContainers(ctx)
			if err != nil {
				errors <- fmt.Errorf("agent %s: %w", a.GetInfo().HostName, err)
				return
			}
			results <- containers
		}(ag)
	}

	// Wait for all agents to complete
	go func() {
		wg.Wait()
		close(results)
		close(errors)
	}()

	// Collect results
	allContainers := make(map[string]*models.Container)
	for containers := range results {
		for _, c := range containers {
			allContainers[c.UniqueID()] = c
		}
	}

	// Log errors
	for err := range errors {
		o.log.Warn(err)
	}

	o.mu.Lock()
	o.containers = allContainers
	o.lastScan = time.Now()
	o.mu.Unlock()

	o.log.Debugf("Scan completed: %d containers from %d agents", len(allContainers), len(o.agents))
}

// processUpdates processes pending updates
func (o *Orchestrator) processUpdates(ctx context.Context) {
	o.mu.RLock()
	containers := make([]*models.Container, 0, len(o.containers))
	for _, c := range o.containers {
		containers = append(containers, c)
	}
	o.mu.RUnlock()

	now := time.Now()

	for _, container := range containers {
		if !container.UpdateAvailable {
			continue
		}

		decision := o.policyEngine.Evaluate(container, now)

		if decision.ShouldUpdate {
			o.log.WithField("container", container.Name).Info("Processing update")
			
			// Notify before update
			if o.notifier != nil {
				o.notifier.NotifyUpdateStarted(ctx, container)
			}

			// Find the agent for this container
			ag, ok := o.agents[container.HostName]
			if !ok {
				o.log.Warnf("No agent found for host: %s", container.HostName)
				continue
			}

			// Perform update
			result, err := o.updater.Update(ctx, container)
			if err != nil {
				o.log.WithField("container", container.Name).Errorf("Update failed: %v", err)
				if o.notifier != nil {
					o.notifier.NotifyUpdateFailed(ctx, container, err)
				}
				continue
			}

			if result.Success {
				if o.notifier != nil {
					o.notifier.NotifyUpdateCompleted(ctx, container, result.NewImage, result.Duration, result.HealthPassed)
				}
			}

			_ = ag // Suppress unused warning
		} else if decision.ShouldQueue {
			o.log.WithField("container", container.Name).Info("Update queued for later")
			if o.notifier != nil {
				o.notifier.NotifyUpdateQueued(ctx, container, decision.NextWindow)
			}
		} else if decision.ShouldNotify {
			o.log.WithField("container", container.Name).Info("Update available (notify only)")
			if o.notifier != nil {
				o.notifier.NotifyUpdateAvailable(ctx, container)
			}
		}
	}
}

// GetAllContainers returns all containers across all agents
func (o *Orchestrator) GetAllContainers() []*models.Container {
	o.mu.RLock()
	defer o.mu.RUnlock()

	containers := make([]*models.Container, 0, len(o.containers))
	for _, c := range o.containers {
		containers = append(containers, c)
	}
	return containers
}

// GetContainersByHost returns containers for a specific host
func (o *Orchestrator) GetContainersByHost(hostName string) []*models.Container {
	o.mu.RLock()
	defer o.mu.RUnlock()

	var containers []*models.Container
	for _, c := range o.containers {
		if c.HostName == hostName {
			containers = append(containers, c)
		}
	}
	return containers
}

// GetAgents returns all agents
func (o *Orchestrator) GetAgents() []*agent.AgentInfo {
	var agents []*agent.AgentInfo
	for _, ag := range o.agents {
		agents = append(agents, ag.GetInfo())
	}
	return agents
}

// GetStats returns orchestrator statistics
func (o *Orchestrator) GetStats() *OrchestratorStats {
	o.mu.RLock()
	defer o.mu.RUnlock()

	stats := &OrchestratorStats{
		TotalContainers: len(o.containers),
		TotalAgents:     len(o.agents),
		LastScan:        o.lastScan,
	}

	for _, c := range o.containers {
		if c.UpdateAvailable {
			stats.UpdatesAvailable++
		}
		if c.IsAutoUpdate() {
			stats.AutoUpdateEnabled++
		}
	}

	for _, ag := range o.agents {
		info := ag.GetInfo()
		if info.Status == agent.AgentStatusOnline {
			stats.OnlineAgents++
		}
	}

	return stats
}

// OrchestratorStats contains orchestrator statistics
type OrchestratorStats struct {
	TotalContainers   int       `json:"total_containers"`
	TotalAgents       int       `json:"total_agents"`
	OnlineAgents      int       `json:"online_agents"`
	UpdatesAvailable  int       `json:"updates_available"`
	AutoUpdateEnabled int       `json:"auto_update_enabled"`
	LastScan          time.Time `json:"last_scan"`
}
