package main

import (
	cmd "github.com/aroki1/pokedex/internal/commands"
	"github.com/aroki1/pokedex/internal/repl"
	"github.com/aroki1/pokedex/internal/state"
)

func main() {
	state := state.InitState()
	commands := cmd.InitCommands(&state)

	repl.Run(commands, &state)
}
