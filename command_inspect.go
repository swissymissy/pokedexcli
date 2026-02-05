package main

import (
	"fmt"
)

func commandInspect(cfg *config, pokeName []string) error {
	if len(pokeName) == 0 {
		fmt.Errorf("you have to give a pokemon name")
	}
	
	if pkm, ok := cfg.caughtPokemon[pokeName[0]]; ok {
		fmt.Printf("Name: %s\n", pkm.Name)
		fmt.Printf("Height: %d decimetres\n", pkm.Height)
		fmt.Printf("Weight: %d hectograms\n", pkm.Weight)
		fmt.Printf("Stats:\n  -BaseStat: %d\n  -Effort: %d\n", pkm.Stats[0].BaseStat, pkm.Stats[0].Effort)
		fmt.Printf("Types:\n  -%s\n", pkm.Types[0].Type.Name)
	} else {
		fmt.Printf("%s is not caught yet!", pokeName[0])
	}
	return nil
}
