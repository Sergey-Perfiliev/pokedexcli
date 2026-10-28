package pokedex

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

type LocationArea struct {
	ID                   int    `json:"id"`
	Name                 string `json:"name"`
	GameIndex            int    `json:"game_index"`
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	Location struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Names []struct {
		Name     string `json:"name"`
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
			MaxChance        int `json:"max_chance"`
			EncounterDetails []struct {
				MinLevel        int   `json:"min_level"`
				MaxLevel        int   `json:"max_level"`
				ConditionValues []any `json:"condition_values"`
				Chance          int   `json:"chance"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
			} `json:"encounter_details"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

type LocationAreasResponse struct {
	Count    int            `json:"count"`
	Next     string         `json:"next"`
	Previous any            `json:"previous"`
	Results  []LocationArea `json:"results"`
}

func GetPokeLocationAreas(offset int) (LocationAreasResponse, error) {
	rawUrl := "https://pokeapi.co/api/v2/location-area"

	u, err := url.Parse(rawUrl)
	if err != nil {
		return LocationAreasResponse{}, fmt.Errorf("error while parsing url %v", err)
	}

	queryParams := u.Query()
	queryParams.Add("limit", "20")
	queryParams.Add("offset", strconv.Itoa(offset))

	u.RawQuery = queryParams.Encode()

	resp, err := http.DefaultClient.Get(u.String())
	if err != nil {
		return LocationAreasResponse{}, fmt.Errorf("error while getting response %v", err)
	}
	defer resp.Body.Close()

	var locations LocationAreasResponse

	err = json.NewDecoder(resp.Body).Decode(&locations)
	if err != nil {
		return LocationAreasResponse{}, fmt.Errorf("error while encode %v", err)
	}

	return locations, nil
}
