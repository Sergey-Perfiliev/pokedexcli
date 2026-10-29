package pokemonapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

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
