package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/NBnY5A/pokedexcli/internal/pokecache"
)

type Pokemon struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
}

type config struct {
	commands      map[string]cliCommand
	next          int
	previous      int
	caughtPokemon map[string]Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config, args ...string) error
}

func startRepl(cfg *config, cache *pokecache.Cache) {
	cfg.commands["help"] = cliCommand{
		name:        "help",
		description: "Displays a help message",
		callback: func(cfg *config, args ...string) error {
			return commandHelp(cfg)
		},
	}
	cfg.commands["exit"] = cliCommand{
		name:        "exit",
		description: "Exit the Pokedex",
		callback: func(cfg *config, args ...string) error {
			return commandExit(cfg)
		},
	}
	cfg.commands["map"] = cliCommand{
		name:        "map",
		description: "Get the next page of locations",
		callback: func(cfg *config, args ...string) error {
			return commandMap(cfg, cache)
		},
	}
	cfg.commands["mapb"] = cliCommand{
		name:        "mapb",
		description: "Get the previous page of locations",
		callback: func(cfg *config, args ...string) error {
			return commandMapb(cfg, cache)
		},
	}
	cfg.commands["explore"] = cliCommand{
		name:        "explore",
		description: "Explore some region to find out which pokemons that region have",
		callback: func(cfg *config, args ...string) error {
			return commandExplore(cfg, cache, args)
		},
	}
	cfg.commands["catch"] = cliCommand{
		name:        "catch",
		description: "Attempt to catch a Pokemon",
		callback: func(cfg *config, args ...string) error {
			return commandCatch(cfg, cache, args)
		},
	}

	fmt.Print("Pokedex > ")

	scanner := bufio.NewScanner(os.Stdin)

	for {
		if ok := scanner.Scan(); !ok {
			panic("something went wrong!")
		}

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		cmd, exists := cfg.commands[words[0]]
		if !exists {
			fmt.Println("Unknown command")
			continue
		}

		if err := cmd.callback(cfg, words[1:]...); err != nil {
			fmt.Printf("an error occurred when trying to execute %s command: %v\n", cmd.name, err)
		}

		fmt.Print("Pokedex > ")
	}
}

func cleanInput(text string) []string {
	text = strings.ToLower(strings.Trim(text, " "))

	words := strings.Split(text, " ")

	return words
}
