package main 

import (
	"fmt"
)

// map function, next page
func commandMap(cfg *config, arg []string) (error) {
	
	var url string
	if cfg.Next == "" {
		url = "https://pokeapi.co/api/v2/location-area"
	} else {
		url = cfg.Next 
	}

	data, err := cfg.pokeapiClient.GetLocationPage(url)
	if err != nil {
		return err
	}

	// assign next and previous url into cfg 
	cfg.Next = data.Next
	cfg.Previous = data.Previous

	for _, eachResult := range data.Results {
		fmt.Println(eachResult.Name)
	}
	return nil
}

// back to previous page 
func commandMapB(cfg *config, arg []string) error {
	var url string
	if cfg.Previous == "" {
		fmt.Print("you're on the first page\n")
		return nil 
	} else {
		url = cfg.Previous
	}

	data, err := cfg.pokeapiClient.GetLocationPage(url)
	if err != nil {
		return err 
	}

	cfg.Next = data.Next
	cfg.Previous = data.Previous

	for _, eachResult := range data.Results {
		fmt.Println(eachResult.Name)
	}

	return nil
}