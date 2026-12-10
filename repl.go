package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Sergey-Perfiliev/pokedexcli/internal/pokeapi"
)

type config struct {
	commands      map[string]cliCommand
	offset        int // Offset of the next page requested by map.
	apiClient     *pokeapi.Client
	pokedex       map[string]pokeapi.PokemonResponse
	exitRequested bool
}

type cliCommand struct {
	argument    string
	description string
	callback    func(*config, string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			description: "Exit the program",
			callback:    commandExit,
		},
		"help": {
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			description: "List the next page of location areas",
			callback:    commandMap,
		},
		"mapb": {
			description: "List the previous page of location areas",
			callback:    commandMapBack,
		},
		"explore": {
			argument:    "area",
			description: "List Pokemon in a location area",
			callback:    commandExplore,
		},
		"catch": {
			argument:    "pokemon",
			description: "Attempt to catch a Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			argument:    "pokemon",
			description: "Show a caught Pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			description: "List all caught Pokemon",
			callback:    commandPokedex,
		},
	}
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for !cfg.exitRequested {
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
		command, ok := cfg.commands[firstWord]
		if !ok {
			fmt.Println("command not found!")
			continue
		}
		argumentCount := 0
		if command.argument != "" {
			argumentCount = 1
		}
		if len(words)-1 != argumentCount {
			fmt.Printf("usage: %s", firstWord)
			if command.argument != "" {
				fmt.Printf(" <%s>", command.argument)
			}
			fmt.Println()
			continue
		}
		param := ""
		if argumentCount == 1 {
			param = words[1]
		}
		err := command.callback(cfg, param)
		if err != nil {
			fmt.Println("error while executing the command:", err)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "reading input:", err)
	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}
