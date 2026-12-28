package repl

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/NBnY5A/pokedexcli/internal/commands"
	"github.com/NBnY5A/pokedexcli/internal/pokecache"
)

func StartRepl(cfg *commands.Config, cache *pokecache.Cache) {
	cfg.Commands["help"] = commands.CliCommand{
		Name:        "help",
		Description: "Displays a help message",
		Callback: func(cfg *commands.Config, cache *pokecache.Cache, args ...string) error {
			return commands.CommandHelp(cfg)
		},
	}
	cfg.Commands["exit"] = commands.CliCommand{
		Name:        "exit",
		Description: "Exit the Pokedex",
		Callback: func(cfg *commands.Config, cache *pokecache.Cache, args ...string) error {
			return commands.CommandExit(cfg)
		},
	}

	cfg.Commands["map"] = commands.CliCommand{
		Name:        "map",
		Description: "Get the next page of locations",
		Callback: func(cfg *commands.Config, cache *pokecache.Cache, args ...string) error {
			return commands.CommandMap(cfg, cache)
		},
	}

	cfg.Commands["mapb"] = commands.CliCommand{
		Name:        "mapb",
		Description: "Get the previous page of locations",
		Callback: func(cfg *commands.Config, cache *pokecache.Cache, args ...string) error {
			return commands.CommandMapb(cfg, cache)
		},
	}

	cfg.Commands["explore"] = commands.CliCommand{
		Name:        "explore <location>",
		Description: "Explore an location area",
		Callback: func(cfg *commands.Config, cache *pokecache.Cache, args ...string) error {
			return commands.CommandExplore(cfg, cache, args)
		},
	}
	cfg.Commands["catch"] = commands.CliCommand{
		Name:        "catch <pokemon_name>",
		Description: "Try to catch a pokemon",
		Callback: func(cfg *commands.Config, cache *pokecache.Cache, args ...string) error {
			return commands.CommandCatch(cfg, cache, args)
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

		cmd, exists := cfg.Commands[words[0]]
		if !exists {
			fmt.Println("Unknown command")
			continue
		}

		if err := cmd.Callback(cfg, cache, words[1:]...); err != nil {
			fmt.Printf("an error occurred when trying to execute %s command: %v\n", cmd.Name, err)
		}

		fmt.Print("Pokedex > ")
	}
}

func cleanInput(text string) []string {
	text = strings.ToLower(strings.Trim(text, " "))

	words := strings.Split(text, " ")

	return words
}
