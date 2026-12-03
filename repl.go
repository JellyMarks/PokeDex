package main
import (
	"strings"
	"fmt"
	"bufio"
	"os"
)

func cleanInput(text string) []string {
	var result [] string
	lowered := strings.ToLower(text)
	result = strings.Fields(lowered)
	return result
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := scanner.Text()
		words := cleanInput(userInput)
		fmt.Printf("Your command was: %s\n", words[0])
	}
}