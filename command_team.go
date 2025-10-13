package main

import (
	"fmt"
	"slices"
)

func commandTeams(cfg *config) error {
	respSchedule, err := cfg.mlbDataClient.ListTeams()
	if err != nil {
		return err
	}

	teams := []string{}

	fmt.Println("These are the teams in the 2025 MLB Post Season:")
	for _, team := range respSchedule.Games {
		if !slices.Contains(teams, team.Home.Name) && team.Home.Name != "Lg Champ #2" && team.Home.Name != "Lg Champ #1" {
			teams = append(teams, team.Home.Name)
			fmt.Println(team.Home.Name)
		}
	}

	return nil
}
