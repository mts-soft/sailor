package main

import (
	"sailor/internal/config"
	"sailor/internal/updater"
	"sailor/pkg/log"
	"time"
)

func main() {
	//load config
	cfg := config.Load()
	log.Info("🚀 Sailor started")
	ticker := time.NewTicker(cfg.CheckInterval)

	defer ticker.Stop()

	for range ticker.C {
		updater.CheckAndUpdate(cfg)
	}
}
