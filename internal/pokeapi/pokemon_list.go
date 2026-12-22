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

type Pokedex struct {
	Name   string `json:"name"`
	XP 	   int    `json:"base_experience"`
	Height int    `json:"height"`
	Weight int    `json:"weight"`
	Stats  []struct {
		Val   int `json:"base_stat"`
		Label struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Label struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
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

func (c *Client) CatchPokemon(pageURL string) (Pokedex, error) {
	d, ok := c.cache.Get(pageURL)
	if ok {
		var catchem Pokedex
		if err := json.Unmarshal(d, &catchem); err != nil {
			return Pokedex{}, err
		}
		return catchem, nil
	}

	res, err := c.httpClient.Get(pageURL)
	if err != nil {
		return Pokedex{}, err
	}
	defer res.Body.Close()

	if res.StatusCode >= 200 && res.StatusCode < 300 {
		body, err := io.ReadAll(res.Body)
		if err != nil {
			return Pokedex{}, err
		}

		var catchem Pokedex
		if err := json.Unmarshal(body, &catchem); err != nil {
			return Pokedex{}, err
		}
		c.cache.Add(pageURL, body)
		return catchem, nil
	}

	return Pokedex{}, errors.New("pokemon not found...")
}