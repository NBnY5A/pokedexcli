package commands

type Config struct {
	Commands map[string]CliCommand
	Next     int
	Previous int
}

type CliCommand struct {
	Name        string
	Description string
	Callback    func(cfg *Config) error
}
