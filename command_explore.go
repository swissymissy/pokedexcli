package main 

import (
	"fmt"

)

func commandExplore(cfg *config, areaName []string) (error) {
	if len(areaName) == 0 {
		return fmt.Errorf("Name has to be a string")
	}

	url := "https://pokeapi.co/api/v2/location-area/" + areaName[0]
	fmt.Printf("Exploring %s...\n", areaName[0])
	data, err := cfg.pokeapiClient.ExplorePokemon(url)
	if err != nil {
		return err 
	}

	fmt.Println("Found Pokemon:")
	for _, pkm := range data.PokemonEncounters {
		fmt.Println(pkm.Pokemon.Name)
	}
	return nil 
}