package main

import (
	"fmt"
)


// help function
func commandHelp(cfg *config, arg []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for _, cmd := range registeredCommands {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	return nil
}