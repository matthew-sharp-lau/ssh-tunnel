package connection

import (
	"context"
	"log"
	"sync"
	"time"

	"ssh-tunnel/internal/config"
	"ssh-tunnel/internal/tunnel"
)

type PersistentTunnel struct {
	tunnelConfig config.TunnelConfig // Store original config to recreate tunnel
	currentTunnel *tunnel.Tunnel    // Current tunnel instance
	ctx           context.Context
	cancel        context.CancelFunc
	mu            sync.Mutex
	stopped       bool
}

func NewPersistentTunnel(tunnel *tunnel.Tunnel) *PersistentTunnel {
	ctx, cancel := context.WithCancel(context.Background())
	return &PersistentTunnel{
		tunnelConfig: tunnel.TunnelConfig, // Save the config
		currentTunnel: tunnel,             // Store initial tunnel
		ctx:          ctx,
		cancel:       cancel,
	}
}

func (pt *PersistentTunnel) Start() {
	go pt.run()
}

func (pt *PersistentTunnel) Stop() {
	pt.mu.Lock()
	defer pt.mu.Unlock()
	
	pt.stopped = true
	pt.cancel()
	
	// Close the current tunnel
	if pt.currentTunnel != nil {
		pt.currentTunnel.Close()
	}
}

func (pt *PersistentTunnel) run() {
	// Attempt initial connection
	if err := pt.connect(); err != nil {
		log.Printf("Failed to establish initial connection for tunnel %s: %v", pt.tunnelConfig.Name, err)
	}

	// Reconnect loop
	for {
		select {
		case <-pt.ctx.Done():
			return
		default:
			// Check if connection is still active
			if pt.currentTunnel == nil || !pt.currentTunnel.IsConnected() {
				log.Printf("Connection lost for tunnel %s, attempting to reconnect...", pt.tunnelConfig.Name)
				
				// Wait before attempting reconnection
				reconnectInterval := time.Duration(pt.tunnelConfig.ReconnectInterval) * time.Second
				if reconnectInterval <= 0 {
					reconnectInterval = 10 * time.Second // Default to 10 seconds
				}
				
				select {
				case <-time.After(reconnectInterval):
					if err := pt.connect(); err != nil {
						log.Printf("Failed to reconnect tunnel %s: %v", pt.tunnelConfig.Name, err)
					}
				case <-pt.ctx.Done():
					return
				}
			}
			
			// Sleep a bit before checking connection status again
			time.Sleep(1 * time.Second)
		}
	}
}

func (pt *PersistentTunnel) connect() error {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	if pt.stopped {
		return nil
	}

	// Close the existing tunnel completely
	if pt.currentTunnel != nil {
		pt.currentTunnel.Close()
		// Wait to ensure connection is completely closed
		time.Sleep(1 * time.Second)
	}

	// Create a completely new tunnel instance with the original config
	pt.currentTunnel = tunnel.NewTunnel(pt.tunnelConfig)

	// Attempt to connect with the fresh tunnel
	if err := pt.currentTunnel.Connect(); err != nil {
		return err
	}

	log.Printf("Successfully connected tunnel %s", pt.tunnelConfig.Name)
	return nil
}

func (pt *PersistentTunnel) IsConnected() bool {
	if pt.currentTunnel == nil {
		return false
	}
	return pt.currentTunnel.IsConnected()
}

func (pt *PersistentTunnel) GetName() string {
	return pt.tunnelConfig.Name
}