package config

import (
	"github.com/joho/godotenv"
	"os"
	"sailor/internal/registry"
	"sailor/pkg/log"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	CheckInterval time.Duration
	Containers    []string
	RegistryURL   string
	RegistryAuth  registry.AuthConfig
	WatchedRepos  []string
}

func Load() Config {
	if err := godotenv.Load(".env"); err != nil {
		log.Info("No .env file loaded:", err)
	}
	intervalStr := getenv("SAILOR_INTERVAL", "300")
	intervalSec, err := strconv.Atoi(intervalStr)
	registryURL := getenv("SAILOR_REGISTRY_URL", "ghcr.io")
	if err != nil {
		log.Info("Invalid SAILOR_INTERVAL, using default 300s:", err)
		intervalSec = 300
	}

	//watched list
	watched := strings.Split(getenv("WATCHED_REPOS", ""), ",")
	for i := range watched {

		watched[i] = strings.TrimSpace(watched[i])
	}

	return Config{
		CheckInterval: time.Duration(intervalSec) * time.Second,
		Containers:    []string{},
		RegistryURL:   registryURL,
		RegistryAuth: registry.AuthConfig{
			Username: getenv("SAILOR_REGISTRY_USER", ""),
			Password: getenv("SAILOR_REGISTRY_PASS", ""),
			IsBearer: getenv("SAILOR_AUTH_BEARER", "false") == "true",
		},
		WatchedRepos: watched,
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
