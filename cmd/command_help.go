package main

import "fmt"

func commandHelp(c *cli) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:\n\n")

	for k, v := range c.commands {
		fmt.Printf("%s: %s\n", k, v.description)
	}
	return nil
}
