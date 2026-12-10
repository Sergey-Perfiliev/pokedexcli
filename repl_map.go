package main

import (
	"fmt"

	"github.com/Sergey-Perfiliev/pokedexcli/internal/pokeapi"
)

func commandMap(cfg *config, param string) error {
	return showMapPage(cfg, cfg.offset)
}

func commandMapBack(cfg *config, param string) error {
	if cfg.offset < 2*pokeapi.PageSize {
		fmt.Println("you're on the first page")
		return nil
	}
	return showMapPage(cfg, cfg.offset-2*pokeapi.PageSize)
}

func showMapPage(cfg *config, offset int) error {
	response, err := cfg.apiClient.GetLocationAreas(offset)
	if err != nil {
		return err
	}
	if len(response.Results) == 0 {
		fmt.Println("No more location areas")
		return nil
	}

	for _, area := range response.Results {
		fmt.Println(area.Name)
	}
	// Commit navigation only after the requested page has loaded successfully.
	cfg.offset = offset + pokeapi.PageSize
	return nil
}
