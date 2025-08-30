package registry

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
)

// GetLatestDigest fetches remote digest for given image:tag
// Example image: "library/nginx", tag: "latest"
func GetLatestDigest(image, tag string, auth AuthConfig, registryURL string) (string, error) {
	if tag == "" {
		tag = "latest"
	}

	// Build manifest URL
	url := fmt.Sprintf("https://%s/v2/%s/manifests/%s", registryURL, image, tag)
	req, _ := http.NewRequest("GET", url, nil)

	//auth
	if auth.IsBearer && auth.Password != "" {
		//bearer token(docker hub)
		req.Header.Set("Authorization", "Bearer "+auth.Password)
	} else if auth.Username != "" && auth.Password != "" {
		// basic auth
		basic := base64.StdEncoding.EncodeToString([]byte([]byte(auth.Username + ":" + auth.Password)))
		req.Header.Set("Authorization", "Basic "+basic)
	}

	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("manifest fetch failed (%d): %s", resp.StatusCode, string(body))
	}

	//digest
	digest := resp.Header.Get("Docker-Content-Digest")
	if digest == "" {
		return "", fmt.Errorf("no digest found in response headers")
	}

	return digest, nil
}
