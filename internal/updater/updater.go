package updater

import (
	"context"
	"fmt"
	"sailor/internal/config"
	"sailor/internal/docker"
	"sailor/internal/registry"
	"sailor/pkg/log"
	"strings"
)

func CheckAndUpdate(cfg config.Config) {
	ctx := context.Background()
	client, client_err := docker.NewClient()
	if client_err != nil {
		log.Error("Cannot create docker client:", client_err)
		return
	}

	containers, err := client.ListContainers(ctx)
	if err != nil {
		log.Error("Cannot list containers:", err)
		return
	}
	for _, ctr := range containers {
		fmt.Println("*****************")
		fmt.Println(ctr.Image)
		fmt.Println("*****************")

		repo, tag := docker.ParseImageReference(ctr.Image)
		fmt.Println(cfg.WatchedRepos)
		if len(cfg.WatchedRepos) > 0 {
			println(isWatchedRepo(repo, cfg.WatchedRepos))
			if !isWatchedRepo(repo, cfg.WatchedRepos) {
				log.Info("Skipping image:", ctr.Image)
				continue

			}
		}
		latest, err := registry.GetLatestDigest(ctr.Image, tag, cfg.RegistryAuth, cfg.RegistryURL)
		if err != nil {
			log.Error("Registry error:", err)
			continue
		}
		if ctr.Image != latest {
			log.Info("Updating container:", ctr.ID)
			err := client.PullImage(ctx, ctr.Image)
			if err != nil {
				log.Error("Pull failed:", err)
				continue
			}
			err = client.RestartContainer(ctx, ctr.ID)
			if err != nil {
				log.Error("Restart failed:", err)
			}

		}

	}

}

func isWatchedRepo(image string, watched []string) bool {
	for _, repo := range watched {
		if strings.HasPrefix(image, repo) {

			return true
		}
	}
	return false
}
