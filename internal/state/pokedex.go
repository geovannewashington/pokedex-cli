package state

import (
	"github.com/geovannewashington/pokedex-cli/internal/model"
)

type Pokedex struct {
	CaughtPokemon map[string]*model.Pokemon
}
