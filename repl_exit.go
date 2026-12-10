package main

import "fmt"

func commandExit(cfg *config, param string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	cfg.exitRequested = true
	return nil
}
