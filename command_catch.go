package main

import (
	"fmt"
	"strings"
	"errors"
	"math/rand"
)

func commandCatch(cfg *config, details []string) error {
	pokemon := strings.Join(details, "")
	if pokemon == "" {
		return errors.New("not a valid pokemon")
	}
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemon

	//Announce the throw.
	fmt.Printf("Throwing a Pokeball at %v...\n", pokemon)

	resp, err := cfg.pokeapiClient.CatchPokemon(url)
	if err != nil {
		return err
	}

	//Roll the die, sized by the Pokemon's difficulty.
	theDie := 700
	theRoll := rand.Intn(theDie)
	xp := resp.XP

	//Adjust dif as neeed.
	if resp.XP > 490 {
		xp = 490
	} else if resp.XP < 210 {
		xp = 210
	} else {
		xp = resp.XP
	}

	//Compare the roll to your target.
	if theRoll > xp {
		//If it wins, say it was caught and store it.
		fmt.Printf("%v was caught!\n", resp.Name)
		cfg.pokedex[pokemon] = resp
		return nil
	}
	//If not, say it escaped.
	fmt.Printf("%v escaped!\n", resp.Name)
	return nil
}