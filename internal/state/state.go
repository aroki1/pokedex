package state

type State struct {
	// map
	Next     string
	Previous string
}

func InitState() State {
	return State{
		Next:     "https://pokeapi.co/api/v2/location-area",
		Previous: "https://pokeapi.co/api/v2/location-area",
	}
}
