package main

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Sergey-Perfiliev/pokedexcli/internal/pokeapi"
	"github.com/Sergey-Perfiliev/pokedexcli/internal/pokecache"
)

type commandTransport func(*http.Request) (*http.Response, error)

func (f commandTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func commandTestConfig(t *testing.T, transport commandTransport) *config {
	t.Helper()
	cache := pokecache.NewCache(time.Minute)
	t.Cleanup(cache.Close)
	return &config{
		commands:  getCommands(),
		apiClient: pokeapi.NewClient(&http.Client{Transport: transport}, cache),
		pokedex:   make(map[string]pokeapi.PokemonResponse),
	}
}

// Only small command output is captured here, so it fits in the pipe buffer.
func captureOutput(t *testing.T, run func()) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	original := os.Stdout
	os.Stdout = writer
	defer func() {
		os.Stdout = original
		writer.Close()
		reader.Close()
	}()
	run()
	writer.Close()
	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestMapNavigation(t *testing.T) {
	requests := 0
	cfg := commandTestConfig(t, func(req *http.Request) (*http.Response, error) {
		requests++
		body := `{"results":[{"name":"forest"}]}`
		if req.URL.Query().Get("offset") == "40" {
			body = `{"results":[]}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	steps := []struct {
		run      func(*config, string) error
		offset   int
		requests int
	}{
		{commandMapBack, 0, 0},
		{commandMap, 20, 1},
		{commandMap, 40, 2},
		{commandMapBack, 20, 2},
		{commandMap, 40, 2},
		{commandMap, 40, 3}, // Empty page must not change navigation.
		{commandMapBack, 20, 3},
	}
	captureOutput(t, func() {
		for i, step := range steps {
			if err := step.run(cfg, ""); err != nil {
				t.Fatalf("step %d: %v", i, err)
			}
			if cfg.offset != step.offset || requests != step.requests {
				t.Fatalf("step %d: offset=%d requests=%d, want offset=%d requests=%d", i, cfg.offset, requests, step.offset, step.requests)
			}
		}
	})
}

func TestMapFailureKeepsPosition(t *testing.T) {
	for _, name := range []string{"map", "mapb"} {
		t.Run(name, func(t *testing.T) {
			cfg := commandTestConfig(t, func(req *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 500, Body: io.NopCloser(strings.NewReader("unavailable"))}, nil
			})
			cfg.offset = 60
			if err := cfg.commands[name].callback(cfg, ""); err == nil {
				t.Fatal("expected request failure")
			}
			if cfg.offset != 60 {
				t.Fatalf("failed command changed offset to %d", cfg.offset)
			}
		})
	}
}

func TestCatchStoresPokemonForOfflineCommands(t *testing.T) {
	requests := 0
	cfg := commandTestConfig(t, func(req *http.Request) (*http.Response, error) {
		requests++
		var body string
		switch req.URL.Path {
		case "/api/v2/pokemon-species/pidgey":
			// A synthetic rate above every possible draw guarantees success.
			body = `{"capture_rate":256}`
		case "/api/v2/pokemon/pidgey":
			body = `{"name":"pidgey","height":3,"weight":18,"stats":[{"base_stat":40,"stat":{"name":"hp"}}],"types":[{"type":{"name":"normal"}},{"type":{"name":"flying"}}]}`
		default:
			t.Fatalf("unexpected request: %s", req.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	output := captureOutput(t, func() {
		if err := commandInspect(cfg, "pidgey"); err != nil {
			t.Fatal(err)
		}
		if err := commandCatch(cfg, "pidgey"); err != nil {
			t.Fatal(err)
		}
		if err := commandInspect(cfg, "pidgey"); err != nil {
			t.Fatal(err)
		}
		if err := commandPokedex(cfg, ""); err != nil {
			t.Fatal(err)
		}
	})
	expected := "you have not caught that pokemon\nThrowing a Pokeball at pidgey...\npidgey was caught!\nName: pidgey\nHeight: 3\nWeight: 18\nStats:\n  -hp: 40\nTypes:\n  - normal\n  - flying\nYour Pokedex:\n  - pidgey\n"
	if output != expected {
		t.Fatalf("output:\n%s\nwant:\n%s", output, expected)
	}
	if requests != 2 {
		t.Fatalf("requests = %d, want 2; inspect/pokedex must not request data", requests)
	}
}

func TestCommandPokedex(t *testing.T) {
	cases := []struct {
		name    string
		pokedex map[string]pokeapi.PokemonResponse
		want    string
	}{
		{
			name: "empty pokedex",
			want: "Nothing caught\n",
		},
		{
			name: "one pokemon",
			pokedex: map[string]pokeapi.PokemonResponse{
				"pidgey": {Name: "pidgey"},
			},
			want: "Your Pokedex:\n  - pidgey\n",
		},
		{
			name: "names are sorted",
			pokedex: map[string]pokeapi.PokemonResponse{
				"pidgey":   {Name: "pidgey"},
				"caterpie": {Name: "caterpie"},
			},
			want: "Your Pokedex:\n  - caterpie\n  - pidgey\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// No API client is provided: this command must use only stored data.
			cfg := &config{pokedex: tc.pokedex}
			output := captureOutput(t, func() {
				if err := commandPokedex(cfg, ""); err != nil {
					t.Fatal(err)
				}
			})
			if output != tc.want {
				t.Errorf("output = %q, want %q", output, tc.want)
			}
		})
	}
}

func TestCommandHelp(t *testing.T) {
	cfg := &config{commands: getCommands()}
	output := captureOutput(t, func() {
		if err := commandHelp(cfg, ""); err != nil {
			t.Fatalf("help should succeed, got %v", err)
		}
	})
	lastPosition := -1
	for _, usage := range []string{
		"catch <pokemon>:", "exit:", "explore <area>:", "help:",
		"inspect <pokemon>:", "map:", "mapb:", "pokedex:",
	} {
		position := strings.Index(output, usage)
		if position <= lastPosition {
			t.Fatalf("help is missing %q or lists commands out of order: %q", usage, output)
		}
		lastPosition = position
	}
}

func TestEscapedPokemonIsNotStored(t *testing.T) {
	requests := 0
	cfg := commandTestConfig(t, func(req *http.Request) (*http.Response, error) {
		requests++
		if req.URL.Path != "/api/v2/pokemon-species/pidgey" {
			t.Fatalf("escaped Pokemon should not trigger a detail request: %s", req.URL.Path)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"capture_rate":0}`)),
		}, nil
	})
	output := captureOutput(t, func() {
		if err := commandCatch(cfg, "pidgey"); err != nil {
			t.Fatal(err)
		}
	})
	if len(cfg.pokedex) != 0 {
		t.Fatal("escaped Pokemon was added to the pokedex")
	}
	if requests != 1 {
		t.Errorf("requests = %d, want 1", requests)
	}
	if !strings.Contains(output, "pidgey escaped!\n") {
		t.Errorf("escape message missing from output: %q", output)
	}
}
