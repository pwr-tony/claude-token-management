package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/tonymora/claude-token-management/internal/application/service"
	"github.com/tonymora/claude-token-management/internal/domain/repository"
	"github.com/tonymora/claude-token-management/internal/infrastructure/config"
	dbusserver "github.com/tonymora/claude-token-management/internal/infrastructure/dbus"
	"github.com/tonymora/claude-token-management/internal/infrastructure/persistence"
)

func main() {
	configPath := flag.String("config", "", "Path to configuration file")
	useAPI := flag.Bool("api", true, "Use Claude API for real-time data (default: true)")
	flag.Parse()

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Create repository - try API first, fall back to file-based
	var repo repository.SessionRepository
	if *useAPI {
		apiRepo, err := persistence.NewAPIRepository(cfg)
		if err != nil {
			log.Printf("Warning: Could not create API repository: %v", err)
			log.Printf("Falling back to file-based repository")
			repo, err = persistence.NewFileRepository(cfg)
			if err != nil {
				log.Fatalf("Failed to create repository: %v", err)
			}
		} else {
			repo = apiRepo
			fmt.Println("Using Claude API for real-time usage data")
		}
	} else {
		repo, err = persistence.NewFileRepository(cfg)
		if err != nil {
			log.Fatalf("Failed to create repository: %v", err)
		}
	}
	defer repo.Close()

	// Create token service
	tokenService := service.NewTokenService(repo)
	defer tokenService.Close()

	// Start watching for changes
	if err := tokenService.StartWatching(); err != nil {
		log.Printf("Warning: Could not start watching: %v", err)
	}

	// Create and start D-Bus server
	dbusServer := dbusserver.NewServer(tokenService, cfg.DBusServiceName)
	if err := dbusServer.Start(); err != nil {
		log.Fatalf("Failed to start D-Bus server: %v", err)
	}
	defer dbusServer.Stop()

	fmt.Printf("Claude Token Manager daemon started\n")
	fmt.Printf("D-Bus service: %s\n", cfg.DBusServiceName)
	fmt.Printf("Poll interval: %d seconds\n", cfg.PollIntervalSeconds)

	// Wait for termination signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\nShutting down...")
}
