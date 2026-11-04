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
