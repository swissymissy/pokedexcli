package main

import (
	"time"
	"github.com/swissymissy/pokedexcli/internal/pokeapi"
	"math/rand"
)

func main() {
	// seeding for new number each run
	rand.Seed(time.Now().UnixNano())

	// initialize a new Client
	pokeClient := pokeapi.NewClient(5 * time.Second, 5 * time.Minute)

	// initialize new config
	cfg := config{
		pokeapiClient: pokeClient,
		caughtPokemon: map[string]pokeapi.Pokemon{},
		Next: "",
		Previous: "",
	}

	loopRepl(&cfg)
}