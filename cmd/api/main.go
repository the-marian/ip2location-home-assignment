package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"ip2location-home-assignment/internal/config"
	ip2CountryRepo "ip2location-home-assignment/internal/ip2country/repository"
	ip2CountryService "ip2location-home-assignment/internal/ip2country/service"
	ip2CountryHttp "ip2location-home-assignment/internal/ip2country/transport/http"
	"ip2location-home-assignment/internal/server"

	"ip2location-home-assignment/internal/server/health"
)

func main() {
	err := run()
	if err != nil {
		log.Fatalf("Error starting server: %s", err)
	}
}

func initServer(cfg *config.Config) (*http.Server, error) {
	mainRouter := server.NewRouter(cfg)

	healthHandler := health.NewHandler()
	healthRouter := health.NewRouter(healthHandler)
	healthRouter.RegisterRoutes(mainRouter)

	ip2CountryRepo, err := ip2CountryRepo.New(&ip2CountryRepo.Config{
		Source:  cfg.IP2CountrySource,
		CSVFile: cfg.IP2CountryCSVFile,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize ip2country repository: %s", err)
	}
	ip2CountryService := ip2CountryService.NewService(ip2CountryRepo)
	ip2CountryHandler := ip2CountryHttp.NewHandler(ip2CountryService)
	ip2CountryRouter := ip2CountryHttp.NewRouter(ip2CountryHandler)
	ip2CountryRouter.RegisterRoutes(mainRouter)

	server, err := server.NewServer(mainRouter, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize server: %s", err)
	}

	return server, nil
}

func run() error {
	cfg, err := config.New()
	if err != nil {
		return fmt.Errorf("failed to initialize config: %s", err)
	}

	server, err := initServer(cfg)
	if err != nil {
		return err
	}

	done := make(chan bool, 1)
	go gracefulShutdown(server, done)

	log.Println("Server up and running")
	err = server.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("http server error: %s", err)
	}

	<-done
	log.Println("Graceful shutdown complete.")
	return nil
}

func gracefulShutdown(apiServer *http.Server, done chan bool) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()

	log.Println("shutting down gracefully, press Ctrl+C again to force")
	stop()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := apiServer.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown with error: %v", err)
	}

	log.Println("Server exiting")
	done <- true
}
