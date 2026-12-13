package main

import (
	"fmt"
	"os"

	"github.com/geovannewashington/pokedex-cli/internal/api"
	"github.com/geovannewashington/pokedex-cli/internal/cli"
	"github.com/geovannewashington/pokedex-cli/internal/state"
)

func main() {
	ctx := &cli.Context{
		State:    state.NewState(),
		Registry: cli.NewCommandRegistry(),
		API:      api.NewClient(),
	}

	if err := cli.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "pokedex: %v\n", err)
		os.Exit(1)
	}
}
