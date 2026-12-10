package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func GetPokemonsByArea(area string) (LocationAreaPokemonResponse, error) {
	rawUrl := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%v", area)

	resp, err := http.DefaultClient.Get(rawUrl)
	if err != nil {
		return LocationAreaPokemonResponse{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return LocationAreaPokemonResponse{}, err
	}

	pokemonsResponse := LocationAreaPokemonResponse{}
	err = json.Unmarshal(dat, &pokemonsResponse)
	if err != nil {
		return LocationAreaPokemonResponse{}, err
	}

	return pokemonsResponse, nil
}

func GetPokemon(name string) (PokemonResponse, error) {
	rawUrl := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%v", name)

	resp, err := http.DefaultClient.Get(rawUrl)
	if err != nil {
		return PokemonResponse{}, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return PokemonResponse{}, err
	}

	pokemonResponse := PokemonResponse{}
	err = json.Unmarshal(data, &pokemonResponse)
	if err != nil {
		return PokemonResponse{}, err
	}

	return pokemonResponse, nil
}
