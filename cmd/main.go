package main

import (
	"time"

	"github.com/NBnY5A/pokedexcli/internal/pokecache"
)

const interval = 5 * time.Minute

func main() {
	config := &config{
		commands:      make(map[string]cliCommand),
		caughtPokemon: make(map[string]Pokemon),
	}
	cache := pokecache.NewCache(interval)
	startRepl(config, cache)
}
