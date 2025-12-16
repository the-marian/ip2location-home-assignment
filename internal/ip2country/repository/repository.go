package repository

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("ip not found in repository")

type Repository interface {
	FindCountry(ip string) (Location, error)
}

type Location struct {
	Country string
	City    string
}

func New(cfg *Config) (Repository, error) {
	switch cfg.Source {
	case "csv":
		return NewCSVRepository(cfg.CSVFile)
	case "dummy":
		return NewDummyRepository(), nil
	default:
		return nil, fmt.Errorf("unknown ip2country source: %s", cfg.Source)
	}
}
