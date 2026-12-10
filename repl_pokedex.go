package main

import (
	"fmt"
	"slices"
)

func commandPokedex(cfg *config, param string) error {
	if len(cfg.pokedex) == 0 {
		fmt.Println("Nothing caught")
		return nil
	}

	names := make([]string, 0, len(cfg.pokedex))
	for name := range cfg.pokedex {
		names = append(names, name)
	}
	slices.Sort(names)

	fmt.Println("Your Pokedex:")
	for _, name := range names {
		fmt.Printf("  - %s\n", name)
	}
	return nil
}
