package models

import (
	"crypto/sha256"
	"fmt"

	"petcarev2/data/traductions"
)

func (r Race) NomFrancais() string {
	fiche := traductions.ChercherRace(r.ID)

	if fiche.Nom != "" {
		return fiche.Nom
	}

	return r.Attributs.Nom
}

func (r Race) DescriptionFrancaise() string {
	fiche := traductions.ChercherRace(r.ID)

	if fiche.Description == "" {
		return ""
	}

	empreinte := fmt.Sprintf(
		"%x",
		sha256.Sum256([]byte(r.Attributs.Description)),
	)

	if empreinte != fiche.DescriptionSHA256 {
		return ""
	}

	return fiche.Description
}

func (r Race) PaysFrancais() string {
	return traductions.TraduirePays(r.Attributs.Origine.Pays)
}

func (r Race) TemperamentsFrancais() []string {
	var resultat []string
	dejaAjoutes := make(map[string]bool)

	for _, temperament := range r.Attributs.Caracteristiques.Temperament {
		traduction := traductions.TraduireTemperament(temperament)

		if traduction != "" && !dejaAjoutes[traduction] {
			resultat = append(resultat, traduction)
			dejaAjoutes[traduction] = true
		}
	}

	return resultat
}
