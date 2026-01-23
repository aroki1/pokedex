package models

type MapBody struct {
	Results []struct {
		Name string `json:"name"`
	} `json:"results"`
}

type ExploreBody struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}
