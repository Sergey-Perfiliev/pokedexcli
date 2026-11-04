package main

import (
	"encoding/json"
	"fmt"

	pokeapi "github.com/Sergey-Perfiliev/pokedexcli/internal/pokeapi"
)

func commandMap(cfg *config, param string) error {
	resp, err := pokeapi.GetPokeLocationAreas(cfg.offset)
	if err != nil {
		return err
	}

	areas := resp.Results
	areasBytes, err := json.Marshal(areas)
	if err != nil {
		return err
	}

	cacheKey := fmt.Sprintf("areas: %v", cfg.offset)
	cfg.cache.Add(cacheKey, areasBytes)

	cfg.offset += 20

	for _, a := range areas {
		fmt.Println(a.Name)
	}

	return nil
}

func commandMapBack(cfg *config, param string) error {
	if cfg.offset < 40 {
		fmt.Println("you're on the first page")
		return nil
	}

	cfg.offset -= 40
	cacheKey := fmt.Sprintf("areas: %v", cfg.offset)

	areasBytes, isFound := cfg.cache.Get(cacheKey)
	if !isFound {
		resp, err := pokeapi.GetPokeLocationAreas(cfg.offset)
		if err != nil {
			cfg.offset += 40
			return err
		}

		areasBytes, err = json.Marshal(resp.Results)
		if err != nil {
			cfg.offset += 40
			return err
		}
		cfg.cache.Add(cacheKey, areasBytes)
	}

	var areas []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(areasBytes, &areas); err != nil {
		cfg.offset += 40
		return err
	}

	cfg.offset += 20

	for _, a := range areas {
		fmt.Println(a.Name)
	}

	return nil
}
