package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/JCien/mlb-data/internal/mlbdataapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	mlbDataClient mlbdataapi.Client
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays the help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exits the MLB-Data app",
			callback:    commandExit,
		},
		"teams": {
			name:        "teams",
			description: "Lists the teams in the post season",
			callback:    commandTeams,
		},
	}
}

func startRepl(cfg *config) {
	// Block and wait for input
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("MLB-Stats > ")
		scanner.Scan()

		input := cleanInput(scanner.Text())
		if len(input) == 0 {
			continue
		}

		args := []string{}
		if len(input) >= 1 {
			args = input[:1]
		}

		command, exists := getCommands()[args[0]]
		if exists {
			err := command.callback(cfg)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Printf("Unknown command: %v\n", args[0])
		}
	}
}

func cleanInput(text string) []string {
	lowerText := strings.ToLower(text)
	final := strings.Fields(lowerText)
	return final
}
