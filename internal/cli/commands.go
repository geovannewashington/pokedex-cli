package cli

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"time"

	"github.com/geovannewashington/pokedex-cli/internal/api"
)

// --- HELPERS:

func printLoading(msg string) {
	for i := range 4 {
		fmt.Printf("\r%s%s", msg, strings.Repeat(".", i))
		time.Sleep(time.Second)
	}

	fmt.Println()
}

func tryCatching(basexp int) bool {
	// I chose a 'inverse linear relationship' for this
	probability := 90 - basexp / 8
	
	if probability < 10 {
		probability = 10
	}

	return rand.IntN(100) < int(probability)
}

// --- COMMANDS:

func Exit(ctx *Context, _ ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func Help(ctx *Context, _ ...string) error {
	fmt.Print(`Welcome to the Pokedex!
Usage:

`)
	for _, cmd := range ctx.Registry.Commands {
		fmt.Printf("%v: %v\n", cmd.name, cmd.description)
	} 	
	return nil
}

func Map(ctx *Context, _ ...string) error {
	response, err := ctx.API.GetLocationAreas(ctx.State.NextLocationAreasURL)
	if err != nil {
		return err
	}

	ctx.State.NextLocationAreasURL = ""
	ctx.State.PreviousLocationAreasURL = ""

	if response.Next != nil {
		ctx.State.NextLocationAreasURL = *response.Next
	}

	if response.Previous != nil {
		ctx.State.PreviousLocationAreasURL = *response.Previous
	}
	
	for _, location := range response.Results {
		fmt.Println(location.Name)
	}
	return nil
}

func MapBack(ctx *Context, _ ...string) error {
	if ctx.State.PreviousLocationAreasURL == "" {
		fmt.Println("you're in the first page")
		return nil
	}

	response, err := ctx.API.GetLocationAreas(ctx.State.PreviousLocationAreasURL)
	if err != nil {
		return err
	}

	ctx.State.NextLocationAreasURL = ""
	ctx.State.PreviousLocationAreasURL = ""

	if response.Next != nil {
		ctx.State.NextLocationAreasURL = *response.Next
	}

	if response.Previous != nil {
		ctx.State.PreviousLocationAreasURL = *response.Previous
	}
	
	for _, location := range response.Results {
		fmt.Println(location.Name)
	}

	return nil
}

// Explore lists all the pokemons found in a locationArea
func Explore(ctx *Context, args ...string) error {
	// no locationArea argument passed
	if len(args) < 2 { return nil }
	
	locationArea := strings.ToLower(args[1])
	
	url := "https://pokeapi.co/api/v2/location-area/" + locationArea
	response, err := ctx.API.GetLocationArea(url)	
	if err != nil {
		if errors.Is(err, api.ErrNotFound) {
			fmt.Println("Location area not found. Check for typos and try again.")
			return nil
		}

		return err
	}

	msg := "Exploring " + locationArea
	printLoading(msg)
	fmt.Println("Found Pokemon:")	
	
	for _, encounter := range response.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func Catch(ctx *Context, args ...string) error {
	// no pokemon name argument passed
	if len(args) < 2 { return nil } 
	
	pokemonName := strings.ToLower(args[1])
	
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemonName
	pokemon, err := ctx.API.GetPokemon(url)
	if err != nil {
		if errors.Is(err, api.ErrNotFound) {
			fmt.Println("Pokémon not found. Check for typos and try again.")
			return nil
		}
		
		return err
	}

	msg := "Throwing a Pokeball at " + pokemonName
	printLoading(msg)

	if ok := tryCatching(pokemon.BaseExperience); ok {
		// ... could catch!
		// Add to the user's Pokedex
		ctx.State.Pokedex.CaughtPokemon[pokemonName] = pokemon;
		fmt.Printf("%s was caught!\n", pokemonName)
		fmt.Println("You may now inspect it with the inspect command.")
	} else {
		// ... could NOT catch!
		// Just print 
		fmt.Printf("%s escaped!\n", pokemonName)
	}

	return nil
}

func Inspect(ctx *Context, args ...string) error {
	// no pokemon name argument passed
	if len(args) < 2 { return nil } 
	
	pokemonName := strings.ToLower(args[1])
	
	// Check if the pokemon is on the user's Pokedex (wether they have caught it)
	pokemon, ok := ctx.State.Pokedex.CaughtPokemon[pokemonName]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\nHeight: %d\nWeight: %d\n",
		pokemon.Name,
		pokemon.Height,
		pokemon.Weight,
	)

	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  - %s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}

	return nil
}

func Pokedex(ctx *Context, _ ...string) error {
	fmt.Println("Your Pokedex:")
	for _, p := range ctx.State.Pokedex.CaughtPokemon {
		fmt.Printf("  - %s\n", p.Name)
	}
	return nil
}
