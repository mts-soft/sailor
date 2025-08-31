package registry

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
)

// GetLatestDigest fetches remote digest for given image:tag
// Example image: "library/nginx", tag: "latest"

func GetLatestDigest(repo, tag string, auth AuthConfig, registryURL string) (string, error) {

	if tag == "" {
		tag = "latest"
	}
	url := fmt.Sprintf("https://%s/v2/%s/manifests/%s", registryURL, repo, tag)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Accept", "application/vnd.docker.distribution.manifest.v2+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 401 {
		realm, service, scope := parseWwwAuth(resp.Header.Get("Www-Authenticate"))

		token, err := fetchBearerToken(realm, service, scope, auth)
		if err != nil {
			return "", err
		}

		req, _ = http.NewRequest("GET", url, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/vnd.docker.distribution.manifest.v2+json")

		resp, err = http.DefaultClient.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
	}

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("manifest fetch failed (%d): %s", resp.StatusCode, string(body))
	}

	digest := resp.Header.Get("Docker-Content-Digest")
	if digest == "" {
		return "", fmt.Errorf("no digest found in response headers")
	}

	return digest, nil
}

func parseWwwAuth(header string) (string, string, string) {
	var realm, service, scope string
	re := regexp.MustCompile(`(\w+)="([^"]+)"`)
	matches := re.FindAllStringSubmatch(header, -1)
	for _, m := range matches {
		switch m[1] {
		case "realm":
			realm = m[2]
		case "service":
			service = m[2]
		case "scope":
			scope = m[2]
		}
	}
	return realm, service, scope
}

func fetchBearerToken(realm, service, scope string, auth AuthConfig) (string, error) {
	url := fmt.Sprintf("%s?service=%s&scope=%s", realm, service, scope)

	req, _ := http.NewRequest("GET", url, nil)

	if auth.Username != "" && auth.Password != "" {
		basic := base64.StdEncoding.EncodeToString([]byte(auth.Username + ":" + auth.Password))
		req.Header.Set("Authorization", "Basic "+basic)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("token fetch failed (%d): %s", resp.StatusCode, string(body))
	}

	var data struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}

	return data.Token, nil
}

/* func GetLatestDigest(image, tag string, auth AuthConfig, registryURL string) (string, error) {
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

	log.Info("Registry request:", url)
	log.Info("Auth header:", req.Header.Get("Authorization"))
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
} */
