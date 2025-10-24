package mlbdataapi

import (
	"encoding/json"
	"io"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func (c *Client) ListPlayers(team string) (RespTeam, error) {
	godotenv.Load(".env")

	apiKey := os.Getenv("mlbAPIKey")

	url := baseURL + "/teams/" + team + "/profile.json"

	if val, ok := c.cache.Get(url); ok {
		teamRoster := RespTeam{}
		err := json.Unmarshal(val, &teamRoster)
		if err != nil {
			return RespTeam{}, err
		}

		return teamRoster, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespTeam{}, err
	}

	req.Header.Add("accept", "application/json")
	req.Header.Add("x-api-key", apiKey)

	res, err := c.httpClient.Do(req)
	if err != nil {
		return RespTeam{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return RespTeam{}, err
	}

	teamRoster := RespTeam{}
	err = json.Unmarshal(data, &teamRoster)
	if err != nil {
		return RespTeam{}, err
	}

	c.cache.Add(url, data)
	return teamRoster, nil
}
