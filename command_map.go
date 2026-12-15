package main

import (
	"fmt"
)

func commandMap(cfg *config, deets []string) error {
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

func commandMapb(cfg *config, deets []string) error {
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
