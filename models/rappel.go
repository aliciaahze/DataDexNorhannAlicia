package models

import (
	"fmt"
	"sort"
	"time"
)

type Rappel struct {
	Titre     string
	Categorie string
	Date      string
	jours     int
	Delai     string
	Imminent  bool
}

func (c ChienPersonnel) Rappels() []Rappel {
	return c.rappelsAu(time.Now())
}

func (c ChienPersonnel) rappelsAu(maintenant time.Time) []Rappel {
	rappels := []Rappel{}

	aujourdhui, _ := time.Parse(
		"2006-01-02",
		maintenant.Format("2006-01-02"),
	)

	ajouter := func(titre, categorie, date string) {
		echeance, err := time.Parse("2006-01-02", date)

		if err != nil {
			return
		}

		jours := int(echeance.Sub(aujourdhui).Hours() / 24)

		if jours < 0 || jours > 30 {
			return
		}

		delai := fmt.Sprintf("Dans %d jours", jours)

		if jours == 0 {
			delai = "Aujourd'hui"
		} else if jours == 1 {
			delai = "Demain"
		}

		rappels = append(rappels, Rappel{
			Titre:     titre,
			Categorie: categorie,
			Date:      echeance.Format("02/01/2006"),
			jours:     jours,
			Delai:     delai,
			Imminent:  jours <= 7,
		})
	}

	for _, vaccin := range c.Vaccinations {
		ajouter(
			vaccin.Nom,
			"vaccinations",
			vaccin.DateRappel,
		)
	}

	for _, rdv := range c.RendezVous {
		ajouter(
			rdv.Motif,
			"rendez-vous",
			rdv.Date,
		)
	}

	sort.SliceStable(rappels, func(i, j int) bool {
		return rappels[i].jours < rappels[j].jours
	})

	return rappels
}
