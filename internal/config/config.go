package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	RateLimitPerSecond int      `env:"RATE_LIMIT_PER_SECOND,required"`
	Port               int      `env:"PORT" envDefault:"8080"`
	CorsAllowedOrigins []string `env:"CORS_ALLOWED_ORIGINS" envDefault:"[\"*\"]"`

	IP2CountrySource  string `env:"IP2COUNTRY_SOURCE" envDefault:"dummy"`
	IP2CountryCSVFile string `env:"IP2COUNTRY_CSV_FILE" envDefault:"ip_data.csv"`
}

func New() (*Config, error) {
	var cfg Config
	err := env.Parse(&cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &cfg, nil
}
