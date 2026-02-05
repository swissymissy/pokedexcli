package main

import (
	"fmt"
	"os"
)

// exit function
func commandExit(cfg *config, arg []string) error {
	fmt.Print("Closing the Pokedex... Goodbye!\n")
	os.Exit(0)
	return nil // unreachable but requred by the function signature
}