package main

import (
	"fmt"
	"strings"
	"errors"
)

func commandInspect(cfg *config, details []string) error {
	pokemon := strings.Join(details, "")
	p, ok := cfg.pokedex[pokemon]
	if !ok {
		return errors.New("you have not caught that pokemon")
	}
	fmt.Printf("Name: %v\n", p.Name)
	fmt.Printf("Height: %v\n", p.Height)
	fmt.Printf("Weight: %v\n", p.Weight)
	fmt.Println("Stats:")
	for _, stat := range p.Stats {
		fmt.Printf("   -%v: %v\n", stat.Label.Name, stat.Val)
		}
	fmt.Println("Types:")
	for _, t := range p.Types {
		fmt.Printf("   - %v\n", t.Label.Name)
	}
	return nil
}