package mlbdataapi

import "time"

type RespSchedule struct {
	Games []struct {
		ID         string    `json:"id,omitempty"`
		GameNumber int       `json:"game_number,omitempty"`
		DayNight   string    `json:"day_night,omitempty"`
		Scheduled  time.Time `json:"scheduled"`
		HomeTeam   string    `json:"home_team,omitempty"`
		AwayTeam   string    `json:"away_team,omitempty"`
		PsRound    string    `json:"ps_round,omitempty"`
		PsGame     string    `json:"ps_game,omitempty"`
		Attendance int       `json:"attendance,omitempty"`
		Reference  string    `json:"reference,omitempty"`
		Venue      struct {
			Name        string `json:"name,omitempty"`
			Capacity    int    `json:"capacity,omitempty"`
			City        string `json:"city,omitempty"`
			State       string `json:"state,omitempty"`
			ID          string `json:"id,omitempty"`
			StadiumType string `json:"stadium_type,omitempty"`
		} `json:"venue"`
		Home struct {
			Name string `json:"name,omitempty"`
			ID   string `json:"id,omitempty"`
			Seed int    `json:"seed,omitempty"`
			Win  int    `json:"win,omitempty"`
			Loss int    `json:"loss,omitempty"`
		} `json:"home"`
		Away struct {
			Name string `json:"name,omitempty"`
			ID   string `json:"id,omitempty"`
			Seed int    `json:"seed,omitempty"`
			Win  int    `json:"win,omitempty"`
			Loss int    `json:"loss,omitempty"`
		} `json:"away"`
		Broadcasts []struct {
			Network string `json:"network,omitempty"`
			Type    string `json:"type,omitempty"`
			Locale  string `json:"locale,omitempty"`
		} `json:"broadcasts,omitempty"`
	} `json:"games,omitempty"`
}
