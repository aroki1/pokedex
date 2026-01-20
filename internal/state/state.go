package state

import (
	"net/http"
	"time"

	"github.com/aroki1/pokedex/internal/cache"
)

type State struct {
	// map
	LocationAreas string
	MapOffset     uint
	Cache         *cache.Cache
	Client        http.Client
}

func InitState() State {
	return State{
		LocationAreas: "https://pokeapi.co/api/v2/location-area/?limit=20",
		MapOffset:     0,
		Cache:         cache.NewCache(time.Hour*24, time.Minute*5),
	}
}
