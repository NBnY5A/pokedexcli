package repl

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/NBnY5A/pokedexcli/internal/commands"
)

func StartRepl(cfg *commands.Config) {
	cfg.Commands["help"] = commands.CliCommand{
		Name:        "help",
		Description: "Displays a help message",
		Callback:    commands.CommandHelp,
	}
	cfg.Commands["exit"] = commands.CliCommand{
		Name:        "exit",
		Description: "Exit the Pokedex",
		Callback:    commands.CommandExit,
	}
	cfg.Commands["map"] = commands.CliCommand{
		Name:        "map",
		Description: "Get the next page of locations",
		Callback:    commands.CommandMap,
	}
	cfg.Commands["mapb"] = commands.CliCommand{
		Name:        "mapb",
		Description: "Get the previous page of locations",
		Callback:    commands.CommandMapb,
	}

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

		if err := cmd.Callback(cfg); err != nil {
			fmt.Printf("an error occurred when trying to execute %s command: %v\n", cmd.Name, err)
		}
	}
}

func cleanInput(text string) []string {
	text = strings.ToLower(strings.Trim(text, " "))

	words := strings.Split(text, " ")

	return words
}
