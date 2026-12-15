package main

import (
	"fmt"
	"strings"
	"errors"
)

func commandExplore(cfg *config, details []string) error {
	locale := strings.Join(details, "-")
	if locale == "" {
		return errors.New("no location listed")
	}
	url := "https://pokeapi.co/api/v2/location-area/" + locale

	respokemans, err := cfg.pokeapiClient.ListPokemon(url)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, r := range respokemans.Encounters {
		fmt.Println("- " + r.Pokemon.Name)
	}

	return nil
}