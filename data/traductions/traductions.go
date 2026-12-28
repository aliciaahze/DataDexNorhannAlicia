package traductions

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed races_fr.json
var donnees []byte

type Fiche struct {
	Nom               string `json:"nom"`
	NomOriginal       string `json:"nom_original"`
	Description       string `json:"description"`
	DescriptionSHA256 string `json:"description_sha256"`
}

type Catalogue struct {
	Races        map[string]Fiche  `json:"races"`
	Pays         map[string]string `json:"pays"`
	Temperaments map[string]string `json:"temperaments"`
}

var catalogue = chargerCatalogue()

func chargerCatalogue() Catalogue {
	var resultat Catalogue

	if err := json.Unmarshal(donnees, &resultat); err != nil {
		panic(err)
	}

	return resultat
}

func ChercherRace(id string) Fiche {
	return catalogue.Races[id]
}

func TraduirePays(pays string) string {
	if traduction, existe := catalogue.Pays[pays]; existe {
		return traduction
	}

	return pays
}

func TraduireTemperament(temperament string) string {
	cle := strings.ToLower(strings.TrimSpace(temperament))
	return catalogue.Temperaments[cle]
}
