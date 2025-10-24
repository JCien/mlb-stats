package mlbdataapi

import (
	"encoding/json"
	"io"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

// List Teams in the Post Season

func (c *Client) ListTeams() (RespSchedule, error) {
	godotenv.Load(".env")

	apiKey := os.Getenv("mlbAPIKey")

	url := baseURL + "/games/2025/PST/schedule.json"

	if val, ok := c.cache.Get(url); ok {
		scheduleResp := RespSchedule{}
		err := json.Unmarshal(val, &scheduleResp)
		if err != nil {
			return RespSchedule{}, err
		}

		return scheduleResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespSchedule{}, err
	}

	req.Header.Add("accept", "application/json")
	req.Header.Add("x-api-key", apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespSchedule{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespSchedule{}, err
	}

	scheduleResp := RespSchedule{}
	err = json.Unmarshal(dat, &scheduleResp)
	if err != nil {
		return RespSchedule{}, err
	}

	c.cache.Add(url, dat)
	return scheduleResp, nil
}
