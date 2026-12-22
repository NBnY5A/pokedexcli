package main

import (
	"github.com/NBnY5A/pokedexcli/internal/commands"
	"github.com/NBnY5A/pokedexcli/internal/repl"
)

func main() {
	config := &commands.Config{
		Commands: make(map[string]commands.CliCommand),
	}
	repl.StartRepl(config)
}
