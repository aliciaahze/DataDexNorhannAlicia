package handlers

import (
	"context"
	"log"
	"net/url"
	"sort"
	"time"

	"petcarev2/data/traductions"
	"petcarev2/models"
)

type SourceSante interface {
	Catalogue(context.Context) ([]models.RaceSante, error)
}

type DonneesSante struct {
	Trouvee      bool
	Indisponible bool
	Incomplete   bool
	Maladies     []string
	URLSource    string
}

func (p *Pages) chargerSante(ctx context.Context, nomRace string) DonneesSante {
	if p.santeAPI == nil {
		return DonneesSante{Indisponible: true}
	}

	ctx, annuler := context.WithTimeout(ctx, 4*time.Second)
	defer annuler()

	catalogue, err := p.santeAPI.Catalogue(ctx)

	if err != nil {
		log.Printf("Breed Health Score API : %v", err)
		return DonneesSante{Indisponible: true}
	}

	race, trouvee := models.TrouverRaceSante(nomRace, catalogue)

	if !trouvee {
		return DonneesSante{}
	}

	resultat := DonneesSante{
		Trouvee: true,
		URLSource: "https://breedhealthscore.com/breed/" +
			url.PathEscape(race.Slug) + "/",
	}

	dejaAjoutees := make(map[string]bool)

	for _, maladie := range race.Maladies {
		nomFrancais, existe := traductions.MaladieFrancaise(maladie)

		if !existe {
			resultat.Incomplete = true
			continue
		}

		if !dejaAjoutees[nomFrancais] {
			resultat.Maladies = append(resultat.Maladies, nomFrancais)
			dejaAjoutees[nomFrancais] = true
		}
	}

	sort.Strings(resultat.Maladies)

	return resultat
}
