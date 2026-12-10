package pokeapi

type NamedResource struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type PokemonStat struct {
	BaseStat int           `json:"base_stat"`
	Stat     NamedResource `json:"stat"`
}

type PokemonType struct {
	Type NamedResource `json:"type"`
}

type PokemonResponse struct {
	Name   string        `json:"name"`
	Height int           `json:"height"`
	Weight int           `json:"weight"`
	Stats  []PokemonStat `json:"stats"`
	Types  []PokemonType `json:"types"`
}

type LocationAreasResponse struct {
	Count    int             `json:"count"`
	Next     *string         `json:"next"`
	Previous *string         `json:"previous"`
	Results  []NamedResource `json:"results"`
}

type PokemonEncounter struct {
	Pokemon NamedResource `json:"pokemon"`
}

type LocationAreaPokemonResponse struct {
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonSpeciesResponse struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	CaptureRate int    `json:"capture_rate"`
}
