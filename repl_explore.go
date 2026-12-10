package main

import "fmt"

func commandExplore(cfg *config, param string) error {
	fmt.Printf("Exploring %s...\n", param)

	response, err := cfg.apiClient.GetPokemonsByArea(param)
	if err != nil {
		return err
	}
	if len(response.PokemonEncounters) == 0 {
		fmt.Println("No Pokemon found")
		return nil
	}

	fmt.Println("Found Pokemon:")
	for _, encounter := range response.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}
	return nil
}
