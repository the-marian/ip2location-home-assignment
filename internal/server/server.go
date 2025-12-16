package server

import (
	"fmt"
	"ip2location-home-assignment/internal/config"
	"net/http"
	"time"

	_ "github.com/joho/godotenv/autoload"
)

func NewServer(router http.Handler, cfg *config.Config) (*http.Server, error) {
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      router,
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server, nil
}
