package commands

import (
	"fmt"
	"os"

	"github.com/aroki1/pokedex/internal/state"
)

/*
inspect : Prints the name, height, weight, stats and type(s) of the. Provide a Pokemon name as argument
pokedex : Prints a list of all the names of the Pokemon the user has caught
help : Displays a help message
exit : Exit the Pokedex
map : Displays the names of 20 location areas in the Pokemon world
mapb : Similar to the map command, however, instead of displaying the next 20 locations, it displays the previous 20 locations
explore : See a list of all the Pokémon in a given area. Provide a location name as argument
catch : Catching Pokemon adds them to the user's Pokedex. Provide a Pokemon name as argument
*/

type Command struct {
	Name        string
	Description string

	Work func() error
}

func InitCommands(state *state.State) map[string]Command {
	return map[string]Command{
		"exit": {
			Name:        "exit",
			Description: "Exit the Pokedex",
			Work: func() error {
				return CommandExit()
			},
		},
		"help": {
			Name:        "help",
			Description: "Displays a help message",
			Work: func() error {
				return CommandHelp()
			},
		},
	}
}

func CommandExit() error {
	os.Exit(0)
	return nil
}

func CommandHelp() error {
	fmt.Printf(`Usage:
	help: Displays a help message
	exit: Exit the Pokedex
`)
	return nil
}
