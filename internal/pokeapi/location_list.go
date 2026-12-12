package pokeapi

import (
	"encoding/json"
	"io"
//	"net/http"
)

type Pokelocale struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func (c *Client) ListLocations(pageURL *string) (Pokelocale, error) {
	url := "https://pokeapi.co/api/v2/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	d, ok := c.cache.Get(url)
	if ok {
		var pokelocales Pokelocale
		if err := json.Unmarshal(d, &pokelocales); err != nil {
			return Pokelocale{}, err
		}
		return pokelocales, nil
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return Pokelocale{}, err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)

	var pokelocales Pokelocale
	if err := json.Unmarshal(body, &pokelocales); err != nil {
		return Pokelocale{}, err
	}

	c.cache.Add(url, body)
	return pokelocales, nil
}