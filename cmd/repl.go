package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Printf("Pokedex > ")

		if ok := scanner.Scan(); !ok {
			panic("something went wrong!")
		}

		text := scanner.Text()

		words := cleanInput(text)

		fmt.Printf("Your command was: %s\n", words[0])
	}
}

func cleanInput(text string) []string {
	text = strings.ToLower(strings.Trim(text, " "))

	words := strings.Split(text, " ")

	return words
}
