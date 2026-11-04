package main

import (
	"encoding/json"
	"fmt"

	"github.com/Sergey-Perfiliev/pokedexcli/internal/pokeapi"
)

func commandExplore(cfg *config, param string) error {
	fmt.Printf("Exploring %v...\n", param)

	cacheKey := fmt.Sprintf("pokemons: %s", param)
	cacheData, isFound := cfg.cache.Get(cacheKey)

	var pokemonsResponse pokeapi.LocationAreaPokemonResponse
	if isFound {
		if err := json.Unmarshal(cacheData, &pokemonsResponse); err != nil {
			return err
		}
	} else {
		var err error
		pokemonsResponse, err = pokeapi.GetPokemonsByArea(param)
		if err != nil {
			return fmt.Errorf("error while getting pokemons")
		}

		cacheData, err = json.Marshal(pokemonsResponse)
		if err != nil {
			return err
		}
		cfg.cache.Add(cacheKey, cacheData)
	}

	pokemons := pokemonsResponse.PokemonEncounters
	if len(pokemons) == 0 {
		return fmt.Errorf("no pokemons found")
	}
	fmt.Println("Found Pokemon:")
	for _, p := range pokemons {
		fmt.Printf(" - %s\n", p.Pokemon.Name)
	}

	return nil
}
