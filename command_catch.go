package main 

import (
	"fmt"
	"math/rand"
)



func commandCatch(cfg *config, pokemon []string) (error) {
	if len(pokemon) == 0 {
		return fmt.Errorf("you have to provide a pokemon name")
	}

	url := "https://pokeapi.co/api/v2/pokemon/" + pokemon[0]

	pkm, err := cfg.pokeapiClient.CatchPokemon(url)
	if err != nil {
		return err
	}

	baseExp := pkm.BaseExperience

	var catchChance int
	if  baseExp < 50 {
		catchChance = 20 // easy catch
	} else if baseExp < 150 {
		catchChance = 50  // 50:50 chance
	} else {
		catchChance = 90 // hard to catch
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon[0])
	roll := rand.Intn(100)
	if roll < catchChance {
		fmt.Printf("%s was caught!\n", pokemon[0])
		fmt.Println("Learn more about it with inspect command")
		cfg.caughtPokemon[pokemon[0]] = pkm
		
	} else {
		fmt.Printf("%s escaped!\n", pokemon[0])
	}

	return nil 
}