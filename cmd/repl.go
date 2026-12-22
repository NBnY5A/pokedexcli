package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

func NewCliCommand(name, description string, callback func() error) cliCommand {
	return cliCommand{name: name, description: description, callback: callback}
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	commands := make(map[string]cliCommand)

	help := NewCliCommand("help", "Displays a help message", commandHelp)
	exit := NewCliCommand("exit", "Exit the Pokedex", commandExit)

	commands["help"] = help
	commands["exit"] = exit

	for {
		if ok := scanner.Scan(); !ok {
			panic("something went wrong!")
		}

		text := scanner.Text()

		words := cleanInput(text)

		switch words[0] {
		case "exit":
			if err := commands["exit"].callback(); err != nil {
				fmt.Printf("an error ocurred when tried to execute exit command")
			}
		case "help":
			if err := commands["help"].callback(); err != nil {
				fmt.Printf("an error ocurred when tried to execute help command")
			}
		default:
			fmt.Println("Unknown command")
		}
	}
}

func cleanInput(text string) []string {
	text = strings.ToLower(strings.Trim(text, " "))

	words := strings.Split(text, " ")

	return words
}
