package docker

import "strings"

// ParseImageRef splits image reference into registry, repo, and tag
func ParseImageRef(image string) (string, string, string) {
	registry := "registry.hub.docker.com"
	repo := image
	tag := "latest"

	if strings.Count(image, "/") > 1 {
		parts := strings.SplitN(image, "/", 2)
		registry = parts[0]
		repo = parts[1]
	}

	if strings.Contains(repo, ":") {
		sub := strings.SplitN(repo, ":", 2)
		return registry, sub[0], sub[1]
	}
	return registry, repo, tag
}
