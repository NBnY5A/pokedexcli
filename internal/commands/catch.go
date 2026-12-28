package commands

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"

	"github.com/NBnY5A/pokedexcli/internal/pokecache"
)

type Pokemon struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
}

func CommandCatch(cfg *Config, cache *pokecache.Cache, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("you must provide a pokemon name")
	}

	pokemonName := args[0]
	url := fmt.Sprintf("%s/pokemon/%s", apiURL, pokemonName)

	var body []byte
	if cachedData, ok := cache.Get(url); ok {
		body = cachedData
	} else {
		resp, err := http.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode > 299 {
			return fmt.Errorf("bad status code: %d", resp.StatusCode)
		}

		body, err = io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		cache.AddKey(url, body)
	}

	var pokemon Pokemon
	if err := json.Unmarshal(body, &pokemon); err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)

	threshold := pokemon.BaseExperience
	roll := rand.Intn(threshold + 50)

	if roll < 50 {
		fmt.Printf("%s escaped!\n", pokemon.Name)
		return nil
	}

	fmt.Printf("%s was caught!\n", pokemon.Name)
	cfg.CaughtPokemon[pokemon.Name] = pokemon

	return nil
}
