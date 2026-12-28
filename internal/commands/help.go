package commands

import (
	"fmt"
)

func CommandHelp(cfg *Config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for k, v := range cfg.Commands {
		fmt.Printf("%s: %s\n", k, v.Description)
	}
	return nil
}
