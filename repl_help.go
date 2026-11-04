package main

import (
	"errors"
	"fmt"
)

func commandHelp(cfg *config, param string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, c := range cfg.commands {
		fmt.Printf("%s: %s\n", c.name, c.description)
	}
	return errors.New("Program helps")
}
