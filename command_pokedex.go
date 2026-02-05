package main 

import (
	"fmt"
)


func commandPokedex(cfg *config, args []string) error {
	if len(cfg.caughtPokemon) == 0 {
		fmt.Println("You haven't caught any Pokemon")
		return nil
	}
	fmt.Println("Your Pokedex:")
	for _, pkm := range cfg.caughtPokemon {
		fmt.Printf(" - %s\n", pkm.Name)
	}
	return nil 
}