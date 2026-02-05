package main

import (
	"strings"
	"bufio"
	"fmt"
	"os"

	"github.com/swissymissy/pokedexcli/internal/pokeapi"
)

type cliCommand struct {
	name string
	description string
	callback func(*config, []string) error
}

type config struct {
	pokeapiClient pokeapi.Client 
	caughtPokemon map[string]pokeapi.Pokemon 	// keep track of pokemon
	Next string 
	Previous string 
}

// map of supported commands
// package declaration 
var registeredCommands map[string]cliCommand
// function scope for the variables and values
func init() {

	registeredCommands = map[string]cliCommand{
		"exit": {
			name: "exit",
			description: "Exit the Pokedex",
			callback: commandExit,
		},
		"help": {
			name: "help",
			description: "Displays help messages",
			callback: commandHelp,
		},
		"map": {
			name: "map",
			description: "Displays the names of 20 location areas in the Pokemon world",
			callback: commandMap,
		},
		"mapb": {
			name: "mapb",
			description: "Displays previous 20 locations",
			callback: commandMapB,
		},
		"explore": {
			name: "explore",
			description: "List all Pokemon located at the area",
			callback: commandExplore,
		},
		"catch": {
			name: "catch",
			description: "Attempt to catch a Pokemon",
			callback: commandCatch,
		},
		"inspect": {
			name: "inspect",
			description: "See details about a Pokemon in collection",
			callback: commandInspect,
		},
		"pokedex": {
			name: "pokedex",
			description: "List of all Pokemon have been caught",
			callback: commandPokedex,
		},
	}
}

// cleaning input func
func cleanInput(text string) []string {
	var result []string // empty slice of string
	lower_txt := strings.ToLower(strings.TrimSpace(text))
	result = strings.Fields(lower_txt)

	return result
}


func loopRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin) // create new Scanner that reads from os.Stdin
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan() // wait for user to type a line, read that line into scanner's interal buffer
		line := scanner.Text() // get the test of the most recently scanned line as a string
		cleanLine := cleanInput(line)
		if len(cleanLine) == 0 {
			continue
		}

		firstWord := cleanLine[0]
		args := []string{}
		if len(cleanLine) > 1 {
			args = cleanLine[1:]
		}
		
		cmd, ok := registeredCommands[firstWord]
		if ok {
			err := cmd.callback(cfg, args)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Print("Unknown Command\n")
		}
		
	}
}