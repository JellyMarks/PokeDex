package main

import (
	"fmt"
)

func commandPokedex(cfg *config, details []string) error {
	pdex := cfg.pokedex

	fmt.Println("Your Pokedex:")

	for pokemon := range pdex {
		fmt.Printf(" - %v\n", pokemon)
	}
	return nil
}