package main

import (
	cmd "github.com/aroki1/pokedex/internal/commands"
	"github.com/aroki1/pokedex/internal/repl"
	"github.com/aroki1/pokedex/internal/state"
	"github.com/sandrolain/httpcache"
)

func main() {
	transport := httpcache.NewMemoryCacheTransport()
	client := *transport.Client()

	state := state.InitState(client)
	commands := cmd.InitCommands(&state)

	repl.Run(commands, &state)
}
