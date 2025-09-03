package updater

import (
	"context"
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
		registryURL, repo, tag := docker.ParseImageRef(ctr.Image)
		if len(cfg.WatchedRepos) > 0 {
			if !isWatchedRepo(ctr.Image, cfg.WatchedRepos) {
				log.Info("Skipping image:", ctr.Image)
				continue

			}
		}

		latest, err := registry.GetLatestDigest(repo, tag, cfg.RegistryAuth, registryURL)

		if err != nil {
			log.Error("Registry error:", err)
			continue
		}

		imgInspect, err := client.InspectImage(ctx, ctr.Image)
		if err != nil {
			log.Error("Image inspect failed:", err)
			continue
		}

		if len(imgInspect.RepoDigests) == 0 {
			log.Info("No RepoDigest found for", ctr.Image)
			continue
		}

		localDigest := imgInspect.RepoDigests[0]
		localHash := strings.Split(localDigest, "@")[1]

		if localHash != latest {
			log.Info("*******************")
			log.Info("check latest")
			log.Info(ctr.ImageID)
			log.Info(latest)
			log.Info("*******************")
			log.Info("Updating container:", ctr.ID)
			err := client.PullImage(ctx, ctr.Image, cfg.RegistryAuth, registryURL)
			if err != nil {
				log.Error("Pull failed:", err)
				continue
			}
			//delete previous, create from new image
			err = client.RecreateContainer(ctx, ctr.ID, cfg.PruneImages)
			if err != nil {
				log.Error("Restart failed", err)
			}

		} else {
			log.Info("Image is latest")
			log.Info(localHash)
			log.Info(latest)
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
