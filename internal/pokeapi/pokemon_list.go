package pokeapi

import (
	"encoding/json"
	"io"
	"errors"
)

type Pokeman struct {
	Encounters  []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func (c *Client) ListPokemon(pageURL string) (Pokeman, error) {
	d, ok := c.cache.Get(pageURL)
	if ok {
		var pokemans Pokeman
		if err := json.Unmarshal(d, &pokemans); err != nil {
			return Pokeman{}, err
		}
		return pokemans, nil
	}

	res, err := c.httpClient.Get(pageURL)
	if err != nil {
		return Pokeman{}, err
	}
	defer res.Body.Close()

	if res.StatusCode >= 200 && res.StatusCode < 300 {
		body, err := io.ReadAll(res.Body)
		if err != nil {
			return Pokeman{}, err
		}

		var pokemans Pokeman
		if err := json.Unmarshal(body, &pokemans); err != nil {
			return Pokeman{}, err
		}
		c.cache.Add(pageURL, body)
		return pokemans, nil
	}

	return Pokeman{}, errors.New("location not found...")
}