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
