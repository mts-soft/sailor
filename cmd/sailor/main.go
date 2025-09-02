package main

import (
	"fmt"
	"sailor/internal/config"
	"sailor/internal/updater"
	"sailor/pkg/log"
	"time"
)

func main() {
	//load config
	cfg := config.Load()
	log.Info("🚀 Sailor started")
	fmt.Println("Watched repos:")
	fmt.Println(cfg.WatchedRepos)
	ticker := time.NewTicker(cfg.CheckInterval)

	defer ticker.Stop()

	for range ticker.C {
		updater.CheckAndUpdate(cfg)
	}
}
