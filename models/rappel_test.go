package models

import (
	"testing"
	"time"
)

func TestRappelsChronologiques(t *testing.T) {
	chien := ChienPersonnel{
		Vaccinations: []Vaccination{
			{
				Nom:        "Vaccin test",
				DateRappel: "2027-01-15",
			},
		},
		RendezVous: []RendezVous{
			{
				Motif: "Contrôle vétérinaire",
				Date:  "2027-01-05",
			},
		},
	}

	date := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	rappels := chien.rappelsAu(date)

	if len(rappels) != 2 {
		t.Fatal("Deux rappels étaient attendus")
	}

	if rappels[0].Titre != "Contrôle vétérinaire" {
		t.Fatal("Les rappels doivent être classés par date")
	}

	if rappels[0].Delai != "Dans 4 jours" {
		t.Fatal("Le délai est incorrect")
	}

	if !rappels[0].Imminent {
		t.Fatal("Le rendez-vous devrait être signalé comme proche")
	}
}

func TestRappelsDatesInvalides(t *testing.T) {
	chien := ChienPersonnel{
		Vaccinations: []Vaccination{
			{Nom: "Date passée", DateRappel: "2026-01-01"},
			{Nom: "Date absente", DateRappel: ""},
			{Nom: "Date invalide", DateRappel: "incorrect"},
			{Nom: "Date éloignée", DateRappel: "2027-06-01"},
		},
	}

	date := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	if len(chien.rappelsAu(date)) != 0 {
		t.Fatal("Aucun rappel ne devrait être affiché")
	}
}

func TestRappelsAujourdhuiDemain(t *testing.T) {
	chien := ChienPersonnel{
		RendezVous: []RendezVous{
			{Motif: "Premier rendez-vous", Date: "2027-01-01"},
			{Motif: "Deuxième rendez-vous", Date: "2027-01-02"},
		},
	}

	date := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	rappels := chien.rappelsAu(date)

	if len(rappels) != 2 {
		t.Fatal("Deux rappels étaient attendus")
	}

	if rappels[0].Delai != "Aujourd'hui" {
		t.Fatal("Le libellé Aujourd'hui était attendu")
	}

	if rappels[1].Delai != "Demain" {
		t.Fatal("Le libellé Demain était attendu")
	}
}

func TestRappelsProfilVide(t *testing.T) {
	chien := ChienPersonnel{}

	if len(chien.Rappels()) != 0 {
		t.Fatal("Un profil vide ne doit afficher aucun rappel")
	}
}
