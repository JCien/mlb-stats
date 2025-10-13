package main

import (
	"time"

	"github.com/JCien/mlb-data/internal/mlbdataapi"
)

func main() {
	mlbClient := mlbdataapi.NewClient(5*time.Second, 5*time.Minute)
	cfg := &config{
		mlbDataClient: mlbClient,
	}
	startRepl(cfg)
}
