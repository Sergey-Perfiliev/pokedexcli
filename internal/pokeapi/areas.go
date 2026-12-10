package pokeapi

import (
	"fmt"
	"net/url"
)

const PageSize = 20

func (c *Client) GetLocationAreas(offset int) (LocationAreasResponse, error) {
	var response LocationAreasResponse
	path := fmt.Sprintf("/location-area?limit=%d&offset=%d", PageSize, offset)
	err := c.getJSON(path, &response)
	return response, err
}

func (c *Client) GetPokemonsByArea(area string) (LocationAreaPokemonResponse, error) {
	var response LocationAreaPokemonResponse
	err := c.getJSON("/location-area/"+url.PathEscape(area), &response)
	return response, err
}
