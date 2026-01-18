package main

import (
	"fmt"
	"os"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

func commandExit() error {
	os.Exit(0)
	return nil
}

func commandHelp() error {
	fmt.Printf(`Usage:
	help: Displays a help message
	exit: Exit the Pokedex
`)
	return nil
}

func main() {
	registryCommands := map[string]cliCommand{
		"exit": cliCommand{
			"exit",
			"Exit the Pokedex",
			commandExit,
		},
		"help": cliCommand{
			"help",
			"Displays a help message",
			commandHelp,
		},
	}

	Run(registryCommands)
}
