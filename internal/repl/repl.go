package repl

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	cmd "github.com/aroki1/pokedex/internal/commands"
	"github.com/aroki1/pokedex/internal/state"
)

func cleanInput(text string) []string {
	cleanText := strings.TrimSpace(text)
	return strings.Split(cleanText, " ")
}

func Run(cmds map[string]cmd.Command, state *state.State) {
	sc := bufio.NewScanner(os.Stdin)

	for {

		fmt.Print("Pokedex > ")

		var userInput string
		if sc.Scan() {
			userInput = sc.Text()
		}

		if err := sc.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "reading line err: ", err)
			return
		}

		parsedInput := cleanInput(userInput)
		commandName := parsedInput[0]
		command, ok := cmds[commandName]
		if !ok {
			fmt.Println("Unknown command. Try to enter 'help'")
			continue
		}

		args := parsedInput[1:]

		err := command.Work(args)

		if err != nil {
			fmt.Fprintln(os.Stdout, "error calling command callback: ", err)
		}
	}
}
