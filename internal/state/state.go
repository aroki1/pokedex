package state

import "net/http"

type State struct {
	// map
	LocationAreas string
	MapOffset     uint
	Client        http.Client
}

func InitState(client http.Client) State {
	return State{
		LocationAreas: "https://pokeapi.co/api/v2/location-area/?limit=20",
		MapOffset:     0,
		Client:        client,
	}
}
