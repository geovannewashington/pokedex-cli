package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/geovannewashington/pokedex-cli/internal/state"
	"github.com/geovannewashington/pokedex-cli/internal/api"
)

const Prompt string = "Pokedex > " 

type Context struct {
	State    *state.State
	Registry  *CommandRegistry
	API       *api.Client
}

type Command struct {
	name        string
	description string
	callback    func(ctx *Context, args ...string) error
}

type CommandRegistry struct {
	Commands map[string]Command
}

func NewCommandRegistry() *CommandRegistry {
	return &CommandRegistry{
		Commands: map[string]Command{
			"exit": {
				"exit",
				"finishes the application gracefully with a nice message",
				Exit,	
			},
			"help": {
				"help",
				"displays this nice little help message",
				Help,	
			},
			"map": {
				"map",
				"browse through location areas in the Pokémon world, 20 at a time",
				Map,	
			},
			"mapb": {
				"mapb",
				"goes back into the previous 20 location areas in the Pokémon world",
				MapBack,	
			},
			"explore": {
				"explore",
				"Explore a certain location-area to discover all the Pokémons there!",
				Explore,	
			},
			"catch": {
				"catch",
				"Try catching a pokemon you've found into your Pokedex!",
				Catch,	
			},
			"inspect": {
				"inspect",
				"Inspect the attributes of a Pokémon you’ve caught!",
				Inspect,	
			},
			"pokedex": {
				"pokedex",
				"See all the Pokémon you've caught so far!",
				Pokedex,	
			},
		},
	}
}

// Start starts the whole REPL process
func Start(ctx *Context) error {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print(Prompt)

		if !scanner.Scan() {
			break // EOF (Ctrl+D) or read error, exit loop
		}
		
		tokens := strings.Split(scanner.Text(), " ")
		if len(tokens) == 0 {
			continue
		}
		command, ok := ctx.Registry.Commands[strings.ToLower(tokens[0])]
		if !ok {
			fmt.Println("Unknown command")
			continue
		} 

		if err := command.callback(ctx, tokens...); err != nil {
			return err
		}
	}	

	if err := scanner.Err(); err != nil {
		return err
	}

	return nil
}
