package main

import (
	"fmt"
	"slices"
)

func commandHelp(cfg *config, param string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")

	names := make([]string, 0, len(cfg.commands))
	for name := range cfg.commands {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		command := cfg.commands[name]
		fmt.Print(name)
		if command.argument != "" {
			fmt.Printf(" <%s>", command.argument)
		}
		fmt.Printf(": %s\n", command.description)
	}
	return nil
}
