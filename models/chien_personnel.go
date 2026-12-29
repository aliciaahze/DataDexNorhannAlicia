package models

type ChienPersonnel struct {
	ID            string        `json:"id"`
	Nom           string        `json:"nom"`
	Race          string        `json:"race"`
	DateNaissance string        `json:"date_naissance"`
	Poids         []MesurePoids `json:"poids"`
	Vaccinations  []Vaccination `json:"vaccinations"`
	Traitements   []Traitement  `json:"traitements"`
	RendezVous    []RendezVous  `json:"rendez_vous"`
}

type MesurePoids struct {
	ID    string  `json:"id"`
	Poids float64 `json:"poids"`
	Date  string  `json:"date"`
}

type Vaccination struct {
	ID              string `json:"id"`
	Nom             string `json:"nom"`
	DateVaccination string `json:"date_vaccination"`
	DateRappel      string `json:"date_rappel"`
	Notes           string `json:"notes"`
}

type Traitement struct {
	ID        string `json:"id"`
	Nom       string `json:"nom"`
	DateDebut string `json:"date_debut"`
	DateFin   string `json:"date_fin"`
	Notes     string `json:"notes"`
}

type RendezVous struct {
	ID          string `json:"id"`
	Motif       string `json:"motif"`
	Date        string `json:"date"`
	Heure       string `json:"heure"`
	Veterinaire string `json:"veterinaire"`
	Notes       string `json:"notes"`
}
