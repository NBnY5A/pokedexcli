package main

import (
	"time"

	"github.com/NBnY5A/pokedexcli/internal/commands"
	"github.com/NBnY5A/pokedexcli/internal/pokecache"
	"github.com/NBnY5A/pokedexcli/internal/repl"
)

const interval = 5 * time.Minute

func main() {
	config := &commands.Config{
		Commands:      make(map[string]commands.CliCommand),
		CaughtPokemon: make(map[string]commands.Pokemon),
	}

	cache := pokecache.NewCache(interval)
	repl.StartRepl(config, cache)
}
