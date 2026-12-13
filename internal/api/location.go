package api

import (
    "github.com/geovannewashington/pokedex-cli/internal/model"
)

func (c *Client) GetLocationAreas(url string) (*model.LocationAreas, error) {
    var resp *model.LocationAreas
    
    if err := c.get(url, &resp); err != nil {
	return nil, err	
    } 

    return resp, nil
}

func (c *Client) GetLocationArea(url string) (*model.LocationArea, error) {
    var resp *model.LocationArea
    
    if err := c.get(url, &resp); err != nil {
	return nil, err	
    } 

    return resp, nil
}
