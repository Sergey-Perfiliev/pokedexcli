package main

import (
	"fmt"

	pokedex "github.com/Sergey-Perfiliev/pokedexcli/internal/pokemonapi"
)

func commandMap(cfg *config) error {
	resp, err := pokedex.GetPokeLocationAreas(cfg.offset)
	areas := resp.Results

	if err != nil {
		return err
	}

	cfg.offset += 20

	for _, a := range areas {
		fmt.Println(a.Name)
	}

	return nil
}

func commandMapBack(cfg *config) error {
	if cfg.offset < 40 {
		fmt.Println("you're on the first page")
		return nil
	}

	cfg.offset -= 40
	resp, err := pokedex.GetPokeLocationAreas(cfg.offset)
	areas := resp.Results

	if err != nil {
		cfg.offset += 40
		return err
	}

	cfg.offset += 20

	for _, a := range areas {
		fmt.Println(a.Name)
	}

	return nil
}
