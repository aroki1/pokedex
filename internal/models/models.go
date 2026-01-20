package models

type MapBody struct {
	Results []struct {
		Name string `json:"name"`
	} `json:"results"`
}
