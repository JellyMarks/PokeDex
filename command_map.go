package main

import (
	"fmt"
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

func commandMap(cfg *config) error {
	reslocations, err := cfg.pokeapiClient.ListLocations(cfg.Next)
	if err != nil {
		return err
	}

	cfg.Next = reslocations.Next
	cfg.Previous = reslocations.Previous

	for _, r := range reslocations.Results {
		fmt.Println(r.Name)
	}

	return nil
}

func commandMapb(cfg *config) error {
	if cfg.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	reslocations, err := cfg.pokeapiClient.ListLocations(cfg.Previous)
	if err != nil {
		return err
	}

	cfg.Next = reslocations.Next
	cfg.Previous = reslocations.Previous

	for _, r := range reslocations.Results {
		fmt.Println(r.Name)
	}

	return nil
}
