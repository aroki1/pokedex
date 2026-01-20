package commands

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/aroki1/pokedex/internal/models"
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
		"map": {
			Name:        "map",
			Description: "Displays the names of 20 location areas in the Pokemon world",
			Work: func() error {
				return CommandMap(state)
			},
		},
		"mapb": {
			Name:        "mapb",
			Description: "Similar to the map command, however, instead of displaying the next 20 locations, it displays the previous 20 locations",
			Work: func() error {
				return CommandMapBack(state)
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
	map: Displays the names of 20 location areas in the Pokemon world
	mapb : Similar to the map command, however, instead of displaying the next 20 locations, it displays the previous 20 locations
`)
	return nil
}

func CommandMap(state *state.State) error {
	err := fetchAndPrintAreaLocations(state)
	if err != nil {
		return err
	}

	state.MapOffset += 20

	return nil
}

func CommandMapBack(state *state.State) error {
	if state.MapOffset < 20 {
		return fmt.Errorf("you're already at the start!")
	}

	state.MapOffset -= 20

	err := fetchAndPrintAreaLocations(state)
	if err != nil {
		return err
	}

	return nil
}

func fetchAndPrintAreaLocations(state *state.State) error {
	resp, err := state.Client.Get(state.LocationAreas + fmt.Sprintf("&offset=%v", state.MapOffset))
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	// if resp.Header.Get(httpcache.XFromCache) == "1" {
	// 	fmt.Printf("\nResponse was cached!\n\n")
	// }

	var locationAreas models.MapBody

	err = json.NewDecoder(resp.Body).Decode(&locationAreas)
	if err != nil {
		return err
	}

	for _, area := range locationAreas.Results {
		fmt.Printf("%v\n", area.Name)
	}
	return nil
}
