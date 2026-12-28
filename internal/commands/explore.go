package commands

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/NBnY5A/pokedexcli/internal/pokecache"
)

type locationAreaEncounter struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func CommandExplore(cfg *Config, cache *pokecache.Cache, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("you must provide a location name")
	}

	areaName := args[0]

	fullURL := fmt.Sprintf("%s/location-area/%s", apiURL, areaName)

	var body []byte
	if cachedData, ok := cache.Get(fullURL); ok {
		body = cachedData
	} else {
		resp, err := http.Get(fullURL)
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

		cache.AddKey(fullURL, body)
	}

	var areaData locationAreaEncounter
	if err := json.Unmarshal(body, &areaData); err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", areaName)
	fmt.Println("Found Pokemon:")
	for _, enc := range areaData.PokemonEncounters {
		fmt.Printf(" - %s\n", enc.Pokemon.Name)
	}

	return nil
}
