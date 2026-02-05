package pokeapi

import (
	"fmt"
	"net/http"
	"time"
	"encoding/json"
	"io"
	"github.com/swissymissy/pokedexcli/internal/pokecache"
)

// response Go struct
type paginatedList struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string    `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

// struct Pokemon encounter
type Location struct {
	ID                   int    `json:"id"`
	Name                 string `json:"name"`
	
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
			MaxChance        int `json:"max_chance"`
			EncounterDetails []struct {
				MinLevel        int   `json:"min_level"`
				MaxLevel        int   `json:"max_level"`
				ConditionValues []any `json:"condition_values"`
				Chance          int   `json:"chance"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
			} `json:"encounter_details"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

// // struct for Pokemon information
// type Pokemon struct {
// 	ID             int    `json:"id"`
// 	Name           string `json:"name"`
// 	BaseExperience int    `json:"base_experience"`
// 	Height         int    `json:"height"`
// 	IsDefault      bool   `json:"is_default"`
// 	Order          int    `json:"order"`
// 	Weight         int    `json:"weight"`


// }

type Pokemon struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	IsDefault      bool   `json:"is_default"`
	Order          int    `json:"order"`
	Weight         int    `json:"weight"`
	Abilities      []struct {
		IsHidden bool `json:"is_hidden"`
		Slot     int  `json:"slot"`
		Ability  struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"ability"`
	} `json:"abilities"`
	Forms []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"forms"`

	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`

}


// a Client object should have 2 attributes: a client , cache
type Client struct {
	httpClient http.Client 
	cache *pokecache.Cache
}

// NewClient will create a new Client 
func NewClient(timeout, cacheInterval time.Duration) Client {
	
	// 1. create new cache for the new client
	newCache := pokecache.NewCache(cacheInterval)

	// 2. create custom client, using http.Client
	// client := http.Client{ Timeout: time.Second * 10,}
	client := http.Client{
		Timeout: timeout,
	}

	// add newCache and client to the Client object and return it
	newClient := Client{
		httpClient: client,
		cache: newCache,
	}

	return newClient
}

// handle HTTP logic, get JSON byte and decode JSON into Go struct
// add caching inside 
func (c *Client) GetLocationPage(url string) (paginatedList, error) {
	
	// check cache first to see if data of this url is already stored in cache
	json_bytes, ok :=  c.cache.Get(url)
	if ok { // found the key in cache
		var data paginatedList
		err := json.Unmarshal(json_bytes, &data)
		if err != nil {
			return paginatedList{}, fmt.Errorf("error decoding cached json bytes: %w", err)
		}
		return data, nil 
	} 

	// data is not in cache. Make new request
	response, err := c.httpClient.Get(url)
	if err != nil {
		return paginatedList{}, fmt.Errorf("error making request: %w", err)
	}
	defer response.Body.Close()

	// using io.ReadAll to extract raw json bytes to store in cache
	jsb, err := io.ReadAll(response.Body)
	if err != nil {
		return paginatedList{}, fmt.Errorf("error reading response body: %w", err) 
	}

	c.cache.Add(url, jsb )	// add new json bytes to our cache

	// decode the json byte into Go struct
	var data paginatedList
	err = json.Unmarshal(jsb, &data)
	if err != nil {
		return paginatedList{}, fmt.Errorf("error decoding json bytes: %w", err) 
	}

	return data, nil
}

func (c *Client) ExplorePokemon(url string) (Location, error) {

	jsbyte, ok := c.cache.Get(url) 
	if ok {
		var data Location
		err := json.Unmarshal(jsbyte, &data)
		if err != nil {
			return Location{}, fmt.Errorf("error decoding json bytes: %w", err)
		}
		return data, nil 
	}

	response, err := c.httpClient.Get(url)
	if err != nil {
		return Location{}, fmt.Errorf("error making request: %w", err)
	}
	defer response.Body.Close()

	jsb , err := io.ReadAll(response.Body)
	if err != nil {
		return Location{}, fmt.Errorf("error reading json bytes in ReadAll: %w", err)
	}

	c.cache.Add(url, jsb) // add to cache

	var data Location
	err = json.Unmarshal(jsb, &data)
	if err != nil {
		return Location{}, fmt.Errorf("err decoding json bytes: %w", err)
	}

	return data, nil 

}

func (c *Client) CatchPokemon(url string) (Pokemon, error) {
	 
	jsbyte, ok := c.cache.Get(url)
	if ok {
		var data Pokemon 
		err := json.Unmarshal(jsbyte, &data)
		if err != nil {
			return Pokemon{}, fmt.Errorf("error decoding json byte from cache: %w", err)
		}
		return data, nil
	}

	response, err := c.httpClient.Get(url)
	if err != nil {
		return Pokemon{}, fmt.Errorf("error making request: %w", err)
	}
	defer response.Body.Close()

	jsb, err := io.ReadAll(response.Body)
	if err != nil {
		return Pokemon{}, fmt.Errorf("error ReadAll json bytes: %w", err)
	}
	var data Pokemon
	err = json.Unmarshal(jsb, &data)
	if err != nil {
		return Pokemon{}, fmt.Errorf("error decoding json byte: %w", err)
	}

	c.cache.Add(url, jsb)	// add to cache

	return data, nil 
}