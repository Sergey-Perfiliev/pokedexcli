package pokeapi

import "net/url"

func (c *Client) GetPokemon(name string) (PokemonResponse, error) {
	var response PokemonResponse
	err := c.getJSON("/pokemon/"+url.PathEscape(name), &response)
	return response, err
}
