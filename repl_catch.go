package main

import (
	"encoding/json"
	"fmt"
	"math/rand"

	"github.com/Sergey-Perfiliev/pokedexcli/internal/pokeapi"
)

func isCaught(captureRate int) bool {
	return rand.Intn(256) < captureRate
}

func catchCommand(cfg *config, param string) error {
	fmt.Printf("Throwing a Pokeball at %s...\n", param)

	cacheKey := fmt.Sprintf("catch: %s", param)
	cacheData, isFound := cfg.cache.Get(cacheKey)

	var pokemonSpeciesResponse pokeapi.PokemonSpeciesResponse
	if isFound {
		if err := json.Unmarshal(cacheData, &pokemonSpeciesResponse); err != nil {
			return err
		}
	} else {
		var err error
		pokemonSpeciesResponse, err = pokeapi.GetPokemonSpecies(param)
		if err != nil {
			return err
		}

		cacheData, err = json.Marshal(pokemonSpeciesResponse)
		if err != nil {
			return err
		}
		cfg.cache.Add(cacheKey, cacheData)
	}

	if isCaught(pokemonSpeciesResponse.CaptureRate) {
		pokemon, err := pokeapi.GetPokemon(param)
		if err != nil {
			return err
		}

		cfg.pokedex[param] = pokemon
		fmt.Printf("%s was caught!\n", param)
	} else {
		fmt.Printf("%s escaped!\n", param)
	}

	return nil
}
