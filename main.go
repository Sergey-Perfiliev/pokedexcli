package main

import (
	"net/http"
	"time"

	"github.com/Sergey-Perfiliev/pokedexcli/internal/pokeapi"
	"github.com/Sergey-Perfiliev/pokedexcli/internal/pokecache"
)

func main() {
	cache := pokecache.NewCache(30 * time.Second)
	defer cache.Close()

	cfg := &config{
		commands:  getCommands(),
		apiClient: pokeapi.NewClient(&http.Client{Timeout: 10 * time.Second}, cache),
		pokedex:   make(map[string]pokeapi.PokemonResponse),
	}
	startRepl(cfg)
}
