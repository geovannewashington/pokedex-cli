package api

import (
    "github.com/geovannewashington/pokedex-cli/internal/model"
)

func (c *Client) GetPokemon(url string) (*model.Pokemon, error) {
    var resp *model.Pokemon
    
    if err := c.get(url, &resp); err != nil {
	return nil, err	
    } 

    return resp, nil
}
