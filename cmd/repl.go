package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cli struct {
	commands map[string]cliCommand
}

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

func NewCli() *cli {
	return &cli{commands: make(map[string]cliCommand)}
}

func (c *cli) GetAllCommands() map[string]cliCommand {
	return c.commands
}

func (c *cli) NewCliCommand(command cliCommand) {
	c.commands[command.name] = command
}

func (c *cli) DeleteCommand(name string) {
	delete(c.commands, name)
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	cli := NewCli()

	cli.NewCliCommand(cliCommand{"help", "Displays a help message", func() error {
		return commandHelp(cli)
	}})
	cli.NewCliCommand(cliCommand{"exit", "Exit the Pokedex", commandExit})

	for {
		if ok := scanner.Scan(); !ok {
			panic("something went wrong!")
		}

		text := scanner.Text()

		words := cleanInput(text)

		switch words[0] {
		case "exit":
			if err := cli.commands[words[0]].callback(); err != nil {
				fmt.Printf("an error ocurred when tried to execute exit command")
			}
		case "help":
			if err := cli.commands[words[0]].callback(); err != nil {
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
