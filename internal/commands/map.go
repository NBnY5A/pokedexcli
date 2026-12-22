package commands

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type locationData struct {
	Results []location `json:"results"`
}

type location struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

const apiURL = "https://pokeapi.co/api/v2"

func CommandMap(cfg *Config) error {
	offset := &cfg.Next
	content, err := fetchData(apiURL, cfg.Next, 20)
	if err != nil {
		return err
	}

	for _, value := range content.Results {
		fmt.Println(value.Name)
	}

	*offset = *offset + 20

	return nil
}

func CommandMapb(cfg *Config) error {
	offset := &cfg.Previous
	if cfg.Previous <= 0 {
		*offset = 0
	}

	content, err := fetchData(apiURL, cfg.Previous, 20)
	if err != nil {
		return err
	}

	for _, value := range content.Results {
		fmt.Println(value.Name)
	}

	*offset = *offset - 20

	return nil
}

func fetchData(url string, offset int, limit int) (locationData, error) {
	fullUrl := fmt.Sprintf("%s/location-area/?offset=%d&limit=%d", url, offset, limit)

	req, err := http.NewRequest("GET", fullUrl, nil)
	if err != nil {
		return locationData{}, fmt.Errorf("failed creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return locationData{}, fmt.Errorf("failed to obtaining response: %w", err)
	}

	decoder := json.NewDecoder(resp.Body)

	var content locationData

	if err := decoder.Decode(&content); err != nil {
		return locationData{}, fmt.Errorf("failed parsing result: %w", err)
	}

	return content, nil
}
