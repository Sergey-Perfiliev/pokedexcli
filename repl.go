package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Sergey-Perfiliev/pokedexcli/internal/pokecache"
)

type config struct {
	commands map[string]cliCommand
	offset   int
	cache    *pokecache.Cache
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, string) error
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
		"explore": {
			name:        "explore",
			description: "explore pokemons in specific areas",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "attempt to catch the Pokemon",
			callback:    catchCommand,
		},
	}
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
		param := ""
		if len(words) > 1 {
			param = words[1]
		}

		for _, c := range cfg.commands {
			if c.name == firstWord {
				c.callback(cfg, param)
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
