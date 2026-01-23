package commands

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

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

	Work func(args []string) error
}

func InitCommands(state *state.State) map[string]Command {
	return map[string]Command{
		"exit": {
			Name:        "exit",
			Description: "Exit the Pokedex",
			Work: func(args []string) error {
				return CommandExit(args)
			},
		},
		"help": {
			Name:        "help",
			Description: "Displays a help message",
			Work: func(args []string) error {
				return CommandHelp(args)
			},
		},
		"map": {
			Name:        "map",
			Description: "Displays the names of 20 location areas in the Pokemon world",
			Work: func(args []string) error {
				return CommandMap(args, state)
			},
		},
		"mapb": {
			Name:        "mapb",
			Description: "Similar to the map command, however, instead of displaying the next 20 locations, it displays the previous 20 locations",
			Work: func(args []string) error {
				return CommandMapBack(args, state)
			},
		},
		"explore": {
			Name:        "explore",
			Description: "See a list of all the Pokémon in a given area. Provide a location name as argument",
			Work: func(args []string) error {
				return CommandExplore(args, state)
			},
		},
	}
}

func CommandExit(args []string) error {
	os.Exit(0)
	return nil
}

func CommandHelp(args []string) error {
	fmt.Printf(`Usage:
	help: Displays a help message
	exit: Exit the Pokedex
	map: Displays the names of 20 location areas in the Pokemon world
	mapb: Similar to the map command, however, instead of displaying the next 20 locations, it displays the previous 20 locations
	explore: See a list of all the Pokémon in a given area. Provide a location name as argument
`)
	return nil
}

func CommandMap(args []string, state *state.State) error {
	err := fetchAndPrintAreaLocations(state)
	if err != nil {
		return err
	}

	state.MapOffset += 20

	return nil
}

func CommandMapBack(args []string, state *state.State) error {
	if state.MapOffset < 20 {
		fmt.Println("you're already at the start!")
		return nil
	}

	state.MapOffset -= 20

	err := fetchAndPrintAreaLocations(state)
	if err != nil {
		return err
	}

	return nil
}

func CommandExplore(args []string, state *state.State) error {
	if len(args) == 0 {
		return fmt.Errorf("please, provide location name")
	}

	reqURL := state.LocationAreas + args[0]

	if val, ok := state.Cache.Get(reqURL); ok {
		// fmt.Println("Cached")
		reader := strings.NewReader(string(val.Data))
		var data models.ExploreBody
		err := decodeResponseInto(reader, &data)
		if err != nil {
			return err
		}

		fmt.Println("Found Pokemon:")

		for _, v := range data.PokemonEncounters {
			fmt.Printf(" - %v\n", v.Pokemon.Name)
		}

		return nil
	}

	fmt.Println(reqURL)
	resp, err := state.Client.Get(reqURL)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	reader := resp.Body

	bytesData, err := io.ReadAll(reader)
	if err != nil {
		return err
	}

	state.Cache.Add(reqURL, bytesData)

	var data models.ExploreBody

	err = decodeResponseInto(bytes.NewReader(bytesData), &data)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")

	for _, v := range data.PokemonEncounters {
		fmt.Printf(" - %v\n", v.Pokemon.Name)
	}

	return nil
}

func fetchAndPrintAreaLocations(state *state.State) error {
	mapURL := state.LocationAreas + fmt.Sprintf("?limit=20&offset=%v", state.MapOffset)
	val, ok := state.Cache.Get(mapURL)

	if ok {
		// fmt.Printf("\nResponse was cached!\n\n")
		reader := strings.NewReader(string(val.Data))

		var data models.MapBody
		err := decodeResponseInto(reader, &data)
		if err != nil {
			return err
		}

		for _, area := range data.Results {
			fmt.Printf("%v\n", area.Name)
		}
		return nil
	}

	resp, err := state.Client.Get(mapURL)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	reader := resp.Body

	bytesData, err := io.ReadAll(reader)
	if err != nil {
		return err
	}

	state.Cache.Add(mapURL, bytesData)

	var data models.MapBody
	err = decodeResponseInto(bytes.NewReader(bytesData), &data)
	if err != nil {
		return err
	}

	for _, area := range data.Results {
		fmt.Printf("%v\n", area.Name)
	}

	return nil
}

func decodeResponseInto(r io.Reader, dest any) error {
	err := json.NewDecoder(r).Decode(dest)
	if err != nil {
		return err
	}
	return nil
}
