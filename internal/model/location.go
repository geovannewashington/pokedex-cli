package model

type LocationAreas struct {
    Count    int            `json:"count"`
    Next     *string        `json:"next"`
    Previous *string        `json:"previous"`
    Results  []LocationArea `json:"results"`
}

type LocationArea struct {
    ID   int                    `json:"id"`
    Name string                 `json:"name"`
    PokemonEncounters []struct {
	Pokemon Pokemon	`json:"pokemon"`
    } `json:"pokemon_encounters"`
}
