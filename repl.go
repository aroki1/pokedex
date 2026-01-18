package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	cleanText := strings.TrimSpace(text)
	return strings.Split(cleanText, " ")
}

func Run(registryCommands map[string]cliCommand) {
	for {
		sc := bufio.NewScanner(os.Stdin)

		fmt.Print("Pokedex > ")

		var userInput string
		if sc.Scan() {
			userInput = sc.Text()
		}

		if err := sc.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "reading line err: ", err)
			return
		}

		command := cleanInput(userInput)[0]
		cliCommand, ok := registryCommands[command]
		if !ok {
			fmt.Println("Unknown command. Try to enter 'help'")
			continue
		}

		err := cliCommand.callback()
		if err != nil {
			fmt.Fprintln(os.Stderr, "error calling command callback: ", err)
		}
	}
}
