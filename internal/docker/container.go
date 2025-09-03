package docker

import (
	"context"
	"fmt"
	"io"
	"sailor/internal/registry"
	"sailor/pkg/log"
	"strings"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
)

type Container struct {
	ID    string
	Image string
}

func (c *Client) RestartContainer(ctx context.Context, containerID string) error {
	return c.cli.ContainerRestart(ctx, containerID, container.StopOptions{})
}
func (c *Client) RecreateContainer(ctx context.Context, containerID string, prune bool) error {
	json, err := c.cli.ContainerInspect(ctx, containerID)
	if err != nil {
		return err
	}

	oldImageID := json.Image
	//stop remove old container
	_ = c.cli.ContainerStop(ctx, containerID, container.StopOptions{})
	_ = c.cli.ContainerRemove(ctx, containerID, container.RemoveOptions{})

	// prepare networking config
	networking := &network.NetworkingConfig{
		EndpointsConfig: json.NetworkSettings.Networks,
	}

	//create new container
	resp, err := c.cli.ContainerCreate(ctx, json.Config, json.HostConfig, networking, nil, json.Name)
	if err != nil {
		return err
	}

	//start container
	err = c.cli.ContainerStart(ctx, resp.ID, container.StartOptions{})
	if err != nil {
		return err
	}
	if prune {
		_, err = c.cli.ImageRemove(ctx, oldImageID, image.RemoveOptions{
			Force:         true,
			PruneChildren: true,
		})
		if err != nil {
			return fmt.Errorf("failed to remove old image %s: %w", oldImageID, err)
		} else {
			log.Info("Oldest image removed.")
		}

	}
	return nil
}

/* func (c *Client) PullImage(ctx context.Context, image_ string) error {
	_, err := c.cli.ImagePull(ctx, image_, image.PullOptions{})
	return err
} */

func (c *Client) PullImage(ctx context.Context, image_ string, auth registry.AuthConfig, registryURL string) error {
	encodedAuth, err := EncodeAuth(auth, registryURL)
	if err != nil {
		return err
	}

	out, err := c.cli.ImagePull(ctx, image_, image.PullOptions{RegistryAuth: encodedAuth})
	if err != nil {
		return err
	}
	defer out.Close()

	_, _ = io.Copy(io.Discard, out)
	return nil
}

func ParseImageReference(reference string) (string, string) {
	parts := strings.Split(reference, ":")
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return reference, "latest"

}
