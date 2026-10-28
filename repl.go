package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	pokedex "github.com/Sergey-Perfiliev/pokedexcli/internal"
)

type config struct {
	commands map[string]cliCommand
	offset   int
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the program",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "get pokemon areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "get prev pokemon areas",
			callback:    commandMapBack,
		},
	}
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

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			fmt.Println()
			break
		}

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		firstWord := words[0]
		if len(words) == 1 {
			for _, c := range cfg.commands {
				if c.name == firstWord {
					c.callback(cfg)
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "reading input:", err)
	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return errors.New("Program exit!")
}

func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, c := range cfg.commands {
		fmt.Printf("%s: %s\n", c.name, c.description)
	}
	return errors.New("Program helps")
}
