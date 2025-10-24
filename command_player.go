package main

import "fmt"

func commandPlayer(cfg *config, args ...string) error {
	if len(args) != 1 {
		// Needs updating
		return fmt.Errorf("Error")
	}
	return nil
}
