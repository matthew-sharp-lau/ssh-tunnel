package manager

import (
	"context"
	"fmt"
	"log"
	"sync"

	"ssh-tunnel/internal/config"
	"ssh-tunnel/internal/connection"
	"ssh-tunnel/internal/tunnel"
)

type TunnelManager struct {
	config     *config.Config
	tunnels    map[string]*connection.PersistentTunnel
	ctx        context.Context
	cancel     context.CancelFunc
	mu         sync.RWMutex
}

func NewTunnelManager(config *config.Config) *TunnelManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &TunnelManager{
		config:  config,
		tunnels: make(map[string]*connection.PersistentTunnel),
		ctx:     ctx,
		cancel:  cancel,
	}
}

func (tm *TunnelManager) Start() error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	// Validate the configuration
	if err := tm.config.Validate(); err != nil {
		return fmt.Errorf("configuration validation failed: %w", err)
	}

	// Create and start each tunnel
	for _, tunnelConfig := range tm.config.Tunnels {
		if _, exists := tm.tunnels[tunnelConfig.Name]; exists {
			log.Printf("Warning: duplicate tunnel name %s, skipping", tunnelConfig.Name)
			continue
		}

		// Create tunnel instance
		tun := tunnel.NewTunnel(tunnelConfig)
		persistentTunnel := connection.NewPersistentTunnel(tun)
		
		// Store the persistent tunnel
		tm.tunnels[tunnelConfig.Name] = persistentTunnel
		
		// Only start the tunnel if it's enabled
		if tunnelConfig.Enable {
			// Start the tunnel with persistent connection
			persistentTunnel.Start()
			log.Printf("Started tunnel: %s", tunnelConfig.Name)
		} else {
			log.Printf("Skipped disabled tunnel: %s", tunnelConfig.Name)
		}
	}

	// Count how many tunnels are actually running (enabled)
	runningCount := 0
	for _, pt := range tm.tunnels {
		if pt.IsConnected() || tm.isTunnelEnabled(pt.GetName()) {
			runningCount++
		}
	}
	
	log.Printf("Started %d/%d configured tunnels", runningCount, len(tm.tunnels))
	return nil
}

// Helper function to check if a tunnel is enabled
func (tm *TunnelManager) isTunnelEnabled(name string) bool {
	for _, tunnelConfig := range tm.config.Tunnels {
		if tunnelConfig.Name == name {
			return tunnelConfig.Enable
		}
	}
	return false // If tunnel not found, consider it not enabled
}

func (tm *TunnelManager) Stop() {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	log.Println("Stopping all tunnels...")
	
	// Stop all tunnels
	for name, pt := range tm.tunnels {
		log.Printf("Stopping tunnel: %s", name)
		pt.Stop()
	}

	// Clear the tunnels map
	tm.tunnels = make(map[string]*connection.PersistentTunnel)
	
	log.Println("All tunnels stopped")
}

func (tm *TunnelManager) StopTunnel(name string) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	pt, exists := tm.tunnels[name]
	if !exists {
		return fmt.Errorf("tunnel %s does not exist", name)
	}

	pt.Stop()
	delete(tm.tunnels, name)
	
	log.Printf("Stopped tunnel: %s", name)
	return nil
}

func (tm *TunnelManager) AddTunnel(tunnelConfig config.TunnelConfig) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if _, exists := tm.tunnels[tunnelConfig.Name]; exists {
		return fmt.Errorf("tunnel %s already exists", tunnelConfig.Name)
	}

	// Create new tunnel instance
	tun := tunnel.NewTunnel(tunnelConfig)
	persistentTunnel := connection.NewPersistentTunnel(tun)
	
	// Add to the tunnels map
	tm.tunnels[tunnelConfig.Name] = persistentTunnel
	
	// Start the tunnel with persistent connection
	persistentTunnel.Start()
	
	log.Printf("Added and started new tunnel: %s", tunnelConfig.Name)
	return nil
}

func (tm *TunnelManager) ListTunnels() []string {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	names := make([]string, 0, len(tm.tunnels))
	for name := range tm.tunnels {
		names = append(names, name)
	}
	return names
}

func (tm *TunnelManager) GetTunnelStatus(name string) (bool, bool, error) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	pt, exists := tm.tunnels[name]
	if !exists {
		return false, false, fmt.Errorf("tunnel %s does not exist", name)
	}

	return true, pt.IsConnected(), nil
}

func (tm *TunnelManager) Run() {
	<-tm.ctx.Done()
	tm.Stop()
}

func (tm *TunnelManager) GetContext() context.Context {
	return tm.ctx
}