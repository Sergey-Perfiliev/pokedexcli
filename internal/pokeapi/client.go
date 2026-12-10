package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/Sergey-Perfiliev/pokedexcli/internal/pokecache"
)

const baseURL = "https://pokeapi.co/api/v2"

type Client struct {
	httpClient *http.Client
	cache      *pokecache.Cache
}

func NewClient(httpClient *http.Client, cache *pokecache.Cache) *Client {
	return &Client{httpClient: httpClient, cache: cache}
}

// getJSON caches only successful responses that decode into the expected type.
func (c *Client) getJSON(path string, target any) error {
	url := baseURL + path
	if data, ok := c.cache.Get(url); ok {
		if err := json.Unmarshal(data, target); err != nil {
			return fmt.Errorf("decode cached response for %s: %w", path, err)
		}
		return nil
	}

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return fmt.Errorf("request %s: %w", path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("request %s: HTTP %d %s", path, resp.StatusCode, http.StatusText(resp.StatusCode))
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response for %s: %w", path, err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("decode response for %s: %w", path, err)
	}

	c.cache.Add(url, data)
	return nil
}
