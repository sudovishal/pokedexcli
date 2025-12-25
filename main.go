package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	pokecache "github.com/sudovishal/pokedexcli/internal"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	cfg := &config{
		nextUrl:     "https://pokeapi.co/api/v2/location-area",
		previousUrl: "",
		pokedex:     make(map[string]Pokemon),
	}

	cache := pokecache.NewCache(10 * time.Minute)
	for {
		fmt.Print("Pokedex >")

		scanner.Scan()
		input := scanner.Text()
		cleaned := CleanInput(input)

		if len(cleaned) == 0 {
			continue
		}

		commandName := cleaned[0]
		args := cleaned[1:]

		command, exists := getCommands(cfg, cache)[commandName]

		if !exists {
			fmt.Println("Unknown Command")
			continue
		}

		command.callback(cfg, cache, args...)
	}
}
