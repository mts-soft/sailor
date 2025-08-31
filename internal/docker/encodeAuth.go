package docker

import (
	"encoding/base64"
	"encoding/json"
	dockerRegistry "github.com/docker/docker/api/types/registry"
	"sailor/internal/registry"
)

func EncodeAuth(auth registry.AuthConfig, server string) (string, error) {
	authConfig := dockerRegistry.AuthConfig{
		Username:      auth.Username,
		Password:      auth.Password,
		ServerAddress: server,
	}
	encodedJSON, err := json.Marshal(authConfig)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(encodedJSON), nil
}
