package pokeapi

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Sergey-Perfiliev/pokedexcli/internal/pokecache"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func testClient(t *testing.T, transport roundTripFunc) *Client {
	t.Helper()
	cache := pokecache.NewCache(time.Minute)
	t.Cleanup(cache.Close)
	return NewClient(&http.Client{Transport: transport, Timeout: time.Second}, cache)
}

func TestEndpointsUseCache(t *testing.T) {
	cases := []struct {
		name string
		path string
		body string
		load func(*Client) error
	}{
		{"pokemon", "/api/v2/pokemon/pidgey", `{"name":"pidgey","height":3,"weight":18,"stats":[{"base_stat":40,"stat":{"name":"hp"}}],"types":[{"type":{"name":"normal"}}]}`, func(c *Client) error {
			pokemon, err := c.GetPokemon("pidgey")
			if err == nil && (pokemon.Name != "pidgey" || pokemon.Height != 3 || pokemon.Weight != 18 || len(pokemon.Stats) != 1 || len(pokemon.Types) != 1) {
				t.Errorf("unexpected Pokemon: %+v", pokemon)
			}
			return err
		}},
		{"species", "/api/v2/pokemon-species/pidgey", `{"id":16,"name":"pidgey","capture_rate":255}`, func(c *Client) error {
			species, err := c.GetPokemonSpecies("pidgey")
			if err == nil && (species.ID != 16 || species.CaptureRate != 255) {
				t.Errorf("unexpected species: %+v", species)
			}
			return err
		}},
		{"areas", "/api/v2/location-area?limit=20&offset=20", `{"count":21,"next":null,"previous":"previous-page","results":[{"name":"forest"}]}`, func(c *Client) error {
			areas, err := c.GetLocationAreas(20)
			if err == nil && (areas.Next != nil || areas.Previous == nil || len(areas.Results) != 1) {
				t.Errorf("unexpected areas: %+v", areas)
			}
			return err
		}},
		{"encounters", "/api/v2/location-area/forest", `{"pokemon_encounters":[{"pokemon":{"name":"pidgey"}}]}`, func(c *Client) error {
			encounters, err := c.GetPokemonsByArea("forest")
			if err == nil && (len(encounters.PokemonEncounters) != 1 || encounters.PokemonEncounters[0].Pokemon.Name != "pidgey") {
				t.Errorf("unexpected encounters: %+v", encounters)
			}
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			client := testClient(t, func(req *http.Request) (*http.Response, error) {
				requests++
				if req.URL.RequestURI() != tc.path {
					t.Errorf("request path = %s, want %s", req.URL.RequestURI(), tc.path)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})
			for range 2 {
				if err := tc.load(client); err != nil {
					t.Fatal(err)
				}
			}
			if requests != 1 {
				t.Fatalf("requests = %d, want 1 (second read should use cache)", requests)
			}
		})
	}
}

func TestFailedResponsesAreNotCached(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    string
		message string
	}{
		{"not found", 404, "Not Found", "HTTP 404"},
		{"server error", 500, `{"name":"pidgey"}`, "HTTP 500"},
		{"invalid JSON", 200, `{invalid`, "decode response"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			client := testClient(t, func(req *http.Request) (*http.Response, error) {
				requests++
				status, body := tc.status, tc.body
				if requests > 1 {
					status, body = http.StatusOK, `{"name":"pidgey"}`
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			if _, err := client.GetPokemon("pidgey"); err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("expected %q error, got %v", tc.message, err)
			}
			for range 2 {
				pokemon, err := client.GetPokemon("pidgey")
				if err != nil || pokemon.Name != "pidgey" {
					t.Fatalf("retry failed: Pokemon=%+v, error=%v", pokemon, err)
				}
			}
			if requests != 2 {
				t.Fatalf("requests = %d, want 2", requests)
			}
		})
	}
}

func TestRequestErrorKeepsCause(t *testing.T) {
	cause := errors.New("connection failed")
	client := testClient(t, func(req *http.Request) (*http.Response, error) {
		return nil, cause
	})
	if _, err := client.GetPokemon("pidgey"); !errors.Is(err, cause) {
		t.Fatalf("error should wrap original cause, got %v", err)
	}
}
