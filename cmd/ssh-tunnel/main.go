package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"ssh-tunnel/internal/config"
	"ssh-tunnel/internal/manager"
)

var (
	configFile = flag.String("config", "config.json", "Path to the configuration file")
)

func main() {
	flag.Parse()

	// Load configuration
	cfg, err := config.LoadConfigFromFile(*configFile)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Create tunnel manager
	tunnelManager := manager.NewTunnelManager(cfg)

	// Set up signal handling for graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	// Start the tunnel manager
	if err := tunnelManager.Start(); err != nil {
		log.Fatalf("Failed to start tunnel manager: %v", err)
	}

	log.Println("SSH Tunnel Manager started successfully")
	log.Printf("Managing %d tunnels", len(cfg.Tunnels))

	// Wait for interrupt signal
	<-sigCh
	log.Println("\nReceived interrupt signal, shutting down...")

	// Stop all tunnels
	tunnelManager.Stop()

	log.Println("SSH Tunnel Manager stopped")
}