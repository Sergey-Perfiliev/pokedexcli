package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func GetPokemonSpecies(pokemonName string) (PokemonSpeciesResponse, error) {
	rawUrl := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon-species/%s", pokemonName)

	resp, err := http.DefaultClient.Get(rawUrl)
	if err != nil {
		return PokemonSpeciesResponse{}, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return PokemonSpeciesResponse{}, err
	}

	pokemonSpeciesResponse := PokemonSpeciesResponse{}
	err = json.Unmarshal(data, &pokemonSpeciesResponse)
	if err != nil {
		return PokemonSpeciesResponse{}, err
	}

	return pokemonSpeciesResponse, nil
}
