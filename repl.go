package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"github.com/JellyMarks/PokeDex/internal/pokeapi"
	"time"
)

// Struct type that describes a command
type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

type config struct {
	pokeapiClient pokeapi.Client
	commands map[string]cliCommand
	Next     *string
	Previous *string
	pokedex map[string]pokeapi.Pokedex
}

func NewConfig() *config {
	return &config{
		pokeapiClient: pokeapi.NewClient(5*time.Second, 5*time.Minute),
		commands:      getCommands(),
		pokedex: make(map[string]pokeapi.Pokedex),
	}
}

func cleanInput(text string) []string {
	var result []string
	lowered := strings.ToLower(text)
	result = strings.Fields(lowered)
	return result
}

func getCommands() map[string]cliCommand {
	// A map of supported commands
	command := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help meessage",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the names of 20 location areas in the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the names of the previous 20 location areas in the Pokemon world",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Displays the names of the possible Pokemon found at the given location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempts to catch the given pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Display the information of the given pokemon if caught",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Display all currently caught pokemon",
			callback:    commandPokedex,
		},
	}
	return command
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := scanner.Text()
		words := cleanInput(userInput)
		if len(words) == 0 {
			continue
		}
		userCom := words[0]
		userDetails := words[1:len(words)]
		com, ok := cfg.commands[userCom]
		if ok {
			err := com.callback(cfg, userDetails)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
