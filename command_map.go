package main

import (
	"fmt"
	"net/http"
	"io"
	"encoding/json"
)


type Pokelocale struct {
	Count    int    `json:"count"`
	Next     *string `json:"next"`
	Previous *string    `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(cfg *config) error {
	url := "https://pokeapi.co/api/v2/location-area/"

	if cfg.Next != nil {
		url = *cfg.Next
	}

	req, _ := http.NewRequest("GET", url, nil)

	res, _ := http.DefaultClient.Do(req)

	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)

	var pokelocales Pokelocale
	if err := json.Unmarshal(body, &pokelocales); err != nil {
		return err
	}

	cfg.Next = pokelocales.Next
	cfg.Previous = pokelocales.Previous

	for _, r := range pokelocales.Results {
		fmt.Println(r.Name)
	}

	return nil
}

func commandMapb(cfg *config) error {
	url := "https://pokeapi.co/api/v2/location-area/"

	if cfg.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	if cfg.Previous != nil {
		url = *cfg.Previous
	}

	req, _ := http.NewRequest("GET", url, nil)

	res, _ := http.DefaultClient.Do(req)

	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)

	var pokelocales Pokelocale
	if err := json.Unmarshal(body, &pokelocales); err != nil {
		return err
	}

	cfg.Next = pokelocales.Next
	cfg.Previous = pokelocales.Previous

	for _, r := range pokelocales.Results {
		fmt.Println(r.Name)
	}

	return nil
}