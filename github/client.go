package github

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"portfolio/cache"
)

type Repository struct {
	Name        string    `json:"name"`
	FullName    string    `json:"full_name"`
	Description string    `json:"description"`
	Language    string    `json:"language"`
	Stars       int       `json:"stargazers_count"`
	Forks       int       `json:"forks_count"`
	UpdatedAt   time.Time `json:"updated_at"`
	HTMLURL     string    `json:"html_url"`
}

type Client struct {
	username string
	client   *http.Client
}

func NewClient(username string) *Client {
	return &Client{
		username: username,
		client:   &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *Client) GetPublicRepos() ([]Repository, error) {
	cacheKey := fmt.Sprintf("repos_%s", c.username)

	var repos []Repository
	found, err := cache.Get(cacheKey, &repos)
	if err == nil && found {
		return repos, nil
	}

	url := fmt.Sprintf("https://api.github.com/users/%s/repos?sort=updated&per_page=100", c.username)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(&repos); err != nil {
		return nil, err
	}

	cache.Set(cacheKey, repos)

	return repos, nil
}

func (c *Client) GetReadme(repoName string) (string, error) {
	cacheKey := fmt.Sprintf("readme_%s_%s", c.username, repoName)

	var readme string
	found, err := cache.Get(cacheKey, &readme)
	if err == nil && found {
		return readme, nil
	}

	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/readme", c.username, repoName)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Accept", "application/vnd.github.v3.raw")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		readme = "No README available for this project."
		cache.Set(cacheKey, readme)
		return readme, nil
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	readme = string(body)

	cache.Set(cacheKey, readme)

	return readme, nil
}
