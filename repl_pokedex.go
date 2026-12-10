package main

import "fmt"

func pokedexCommand(cfg *config, param string) error {
	if len(cfg.pokedex) == 0 {
		fmt.Println("Nothing caught")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for name := range cfg.pokedex {
		fmt.Printf("  - %s\n", name)
	}

	return nil
}
