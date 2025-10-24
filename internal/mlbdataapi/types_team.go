package mlbdataapi

import "time"

type RespTeam struct {
	Name                 string `json:"name"`
	Market               string `json:"market"`
	Abbr                 string `json:"abbr"`
	ID                   string `json:"id"`
	Founded              int    `json:"founded"`
	Owner                string `json:"owner"`
	GeneralManager       string `json:"general_manager"`
	President            string `json:"president"`
	Mascot               string `json:"mascot"`
	Nicknames            string `json:"nicknames"`
	Sponsor              string `json:"sponsor"`
	FightSong            string `json:"fight_song"`
	ChampionshipsWon     int    `json:"championships_won"`
	ChampionshipSeasons  string `json:"championship_seasons"`
	ConferenceTitles     int    `json:"conference_titles"`
	DivisionTitles       int    `json:"division_titles"`
	RetiredNumbers       string `json:"retired_numbers"`
	PlayoffAppearances   int    `json:"playoff_appearances"`
	MinorleagueAffiliate string `json:"minorleague_affiliate"`
	TeamColors           []struct {
		Type     string `json:"type"`
		HexColor string `json:"hex_color"`
		RgbColor struct {
			Red   int `json:"red"`
			Green int `json:"green"`
			Blue  int `json:"blue"`
		} `json:"rgb_color"`
	} `json:"team_colors"`
	Venue struct {
		Name             string `json:"name"`
		Market           string `json:"market"`
		Capacity         int    `json:"capacity"`
		Surface          string `json:"surface"`
		Address          string `json:"address"`
		City             string `json:"city"`
		State            string `json:"state"`
		Zip              string `json:"zip"`
		Country          string `json:"country"`
		ID               string `json:"id"`
		FieldOrientation string `json:"field_orientation"`
		StadiumType      string `json:"stadium_type"`
		TimeZone         string `json:"time_zone"`
		Location         struct {
			Lat string `json:"lat"`
			Lng string `json:"lng"`
		} `json:"location"`
	} `json:"venue"`
	League struct {
		Alias string `json:"alias"`
		Name  string `json:"name"`
		ID    string `json:"id"`
	} `json:"league"`
	Division struct {
		Alias string `json:"alias"`
		Name  string `json:"name"`
		ID    string `json:"id"`
	} `json:"division"`
	Staff []struct {
		FullName  string `json:"full_name"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Position  string `json:"position"`
		ID        string `json:"id"`
	} `json:"staff"`
	Players []struct {
		ID              string    `json:"id"`
		Status          string    `json:"status"`
		Position        string    `json:"position"`
		PrimaryPosition string    `json:"primary_position"`
		FirstName       string    `json:"first_name"`
		LastName        string    `json:"last_name"`
		PreferredName   string    `json:"preferred_name"`
		JerseyNumber    string    `json:"jersey_number,omitempty"`
		FullName        string    `json:"full_name"`
		Height          string    `json:"height"`
		Weight          string    `json:"weight"`
		ThrowHand       string    `json:"throw_hand"`
		BatHand         string    `json:"bat_hand"`
		College         string    `json:"college,omitempty"`
		HighSchool      string    `json:"high_school,omitempty"`
		Birthdate       string    `json:"birthdate"`
		Birthstate      string    `json:"birthstate,omitempty"`
		Birthcountry    string    `json:"birthcountry"`
		Birthcity       string    `json:"birthcity"`
		ProDebut        string    `json:"pro_debut"`
		Updated         time.Time `json:"updated"`
		Salary          int       `json:"salary,omitempty"`
		RookieYear      int       `json:"rookie_year"`
		Reference       string    `json:"reference"`
		Active          bool      `json:"active"`
		Dl60            bool      `json:"dl60,omitempty"`
		Injuries        []struct {
			ID         string `json:"id"`
			Comment    string `json:"comment"`
			Desc       string `json:"desc"`
			Status     string `json:"status"`
			StartDate  string `json:"start_date"`
			UpdateDate string `json:"update_date"`
		} `json:"injuries,omitempty"`
		Suffix string `json:"suffix,omitempty"`
	} `json:"players"`
	Comment string `json:"_comment"`
}
