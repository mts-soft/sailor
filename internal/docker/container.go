package docker

import (
	"context"
	"strings"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
)

type Container struct {
	ID    string
	Image string
}

func (c *Client) RestartContainer(ctx context.Context, containerID string) error {
	return c.cli.ContainerRestart(ctx, containerID, container.StopOptions{})
}

func (c *Client) PullImage(ctx context.Context, image_ string) error {
	_, err := c.cli.ImagePull(ctx, image_, image.PullOptions{})
	return err
}

func ParseImageReference(reference string) (string, string) {
	parts := strings.Split(reference, ":")
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return reference, "latest"

}
