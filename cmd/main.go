package main

func main() {
	config := &config{
		commands: make(map[string]cliCommand),
	}
	startRepl(config)
}
