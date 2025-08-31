package docker

import (
	"context"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"io"
	"sailor/internal/registry"
	"strings"
)

type Container struct {
	ID    string
	Image string
}

func (c *Client) RestartContainer(ctx context.Context, containerID string) error {
	return c.cli.ContainerRestart(ctx, containerID, container.StopOptions{})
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
