package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/NBnY5A/pokedexcli/internal/pokecache"
)

type locationData struct {
	Results []location `json:"results"`
}

type location struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

const apiURL = "https://pokeapi.co/api/v2"

func commandMap(cfg *config, cache *pokecache.Cache) error {
	offset := &cfg.next
	fullUrl := fmt.Sprintf("%s/location-area/?offset=%d&limit=%d", apiURL, cfg.next, 20)

	raw, ok := cache.Get(fullUrl)

	if !ok {
		content, err := fetchData(fullUrl, cfg.next, 20)
		if err != nil {
			return err
		}

		cache.AddKey(fullUrl, content)
		raw = content
	}
	// } else {
	// 	log.Print("Retrieve data from cache")
	// }

	var location locationData

	if err := json.Unmarshal(raw, &location); err != nil {
		log.Fatal("failed to unmarshal json")
		return err
	}

	for _, value := range location.Results {
		fmt.Println(value.Name)
	}

	*offset = *offset + 20

	return nil
}

func commandMapb(cfg *config, cache *pokecache.Cache) error {
	offset := &cfg.previous
	if cfg.previous <= 0 {
		*offset = 0
	}

	fullUrl := fmt.Sprintf("%s/location-area/?offset=%d&limit=%d", apiURL, cfg.previous, 20)

	raw, ok := cache.Get(fullUrl)

	if !ok {
		content, err := fetchData(fullUrl, cfg.previous, 20)
		if err != nil {
			return err
		}

		cache.AddKey(fullUrl, content)
		raw = content
	}
	// } else {
	// 	log.Print("Retrieve data from cache")
	// }

	var location locationData

	if err := json.Unmarshal(raw, &location); err != nil {
		log.Fatal("failed to unmarshal json")
		return err
	}

	for _, value := range location.Results {
		fmt.Println(value.Name)
	}

	*offset = *offset - 20
	return nil
}

func fetchData(url string, offset int, limit int) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed obtaining response: %w", err)
	}
	defer resp.Body.Close()

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed reading response body: %w", err)
	}

	return content, nil
}
