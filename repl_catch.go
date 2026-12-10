package main

import (
	"fmt"
	"math/rand"
)

func isCaught(captureRate int) bool {
	return rand.Intn(256) < captureRate
}

func commandCatch(cfg *config, param string) error {
	fmt.Printf("Throwing a Pokeball at %s...\n", param)

	species, err := cfg.apiClient.GetPokemonSpecies(param)
	if err != nil {
		return err
	}
	if !isCaught(species.CaptureRate) {
		fmt.Printf("%s escaped!\n", param)
		return nil
	}

	pokemon, err := cfg.apiClient.GetPokemon(param)
	if err != nil {
		return err
	}
	cfg.pokedex[param] = pokemon
	fmt.Printf("%s was caught!\n", param)
	return nil
}
