package models

type RaceSante struct {
	Nom      string   `json:"breed"`
	Slug     string   `json:"slug"`
	URL      string   `json:"url"`
	Maladies []string `json:"conditions"`
}

type ReponseSante struct {
	Dataset string      `json:"dataset"`
	Licence string      `json:"licence"`
	Total   int         `json:"total"`
	Races   []RaceSante `json:"breeds"`
}
