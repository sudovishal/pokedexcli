package main

import (
	// "bufio"
	"fmt"
	// "os"
	"time"

	"github.com/peterh/liner"
	pokecache "github.com/sudovishal/pokedexcli/internal"
)

func main() {
	// OLD: scanner-based input (no arrow key support)
	// scanner := bufio.NewScanner(os.Stdin)

	// NEW: liner-based input (supports up/down arrow history)
	line := liner.NewLiner()
	defer line.Close()
	line.SetCtrlCAborts(true)

	cfg := &config{
		nextUrl:     "https://pokeapi.co/api/v2/location-area",
		previousUrl: "",
		pokedex:     make(map[string]Pokemon),
	}

	cache := pokecache.NewCache(10 * time.Minute)
	for {
		// OLD: manual prompt + scanner
		// fmt.Print("Pokedex >")
		// scanner.Scan()
		// input := scanner.Text()

		// NEW: liner handles the prompt and reads input with arrow key support
		input, err := line.Prompt("Pokedex > ")
		if err != nil {
			fmt.Println("\nClosing the Pokedex... Goodbye!")
			break
		}

		cleaned := CleanInput(input)

		if len(cleaned) == 0 {
			continue
		}

		cfg.history = append(cfg.history, input)
		line.AppendHistory(input)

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
