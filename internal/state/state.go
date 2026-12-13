package state

import "github.com/geovannewashington/pokedex-cli/internal/model"

// State holds pagination state of the application
type State struct {
	NextLocationAreasURL     string
	PreviousLocationAreasURL string   
	Pokedex                  *Pokedex
}

func NewState() *State {
	return &State{
		// start at the base url, the first page
		NextLocationAreasURL:   "https://pokeapi.co/api/v2/location-area/",
		Pokedex: &Pokedex{
			CaughtPokemon: make(map[string]*model.Pokemon),
		},
	}
}
