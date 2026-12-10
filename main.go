package main

import (
	"time"

	"github.com/Sergey-Perfiliev/pokedexcli/internal/pokeapi"
	"github.com/Sergey-Perfiliev/pokedexcli/internal/pokecache"
)

func main() {
	cfg := &config{
		commands: getCommands(),
		offset:   0,
		cache:    pokecache.NewCache(time.Second * 30),
		pokedex:  make(map[string]pokeapi.PokemonResponse),
	}
	startRepl(cfg)
}
