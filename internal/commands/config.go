package commands

import (
	"github.com/NBnY5A/pokedexcli/internal/pokecache"
)

const apiURL = "https://pokeapi.co/api/v2"

type Config struct {
	Commands      map[string]CliCommand
	Next          int
	Previous      int
	CaughtPokemon map[string]Pokemon
}

type CliCommand struct {
	Name        string
	Description string
	Callback    func(cfg *Config, cache *pokecache.Cache, args ...string) error
}
