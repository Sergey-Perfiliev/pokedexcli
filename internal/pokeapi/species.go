package pokeapi

import "net/url"

func (c *Client) GetPokemonSpecies(name string) (PokemonSpeciesResponse, error) {
	var response PokemonSpeciesResponse
	err := c.getJSON("/pokemon-species/"+url.PathEscape(name), &response)
	return response, err
}
