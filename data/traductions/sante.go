package traductions

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed sante_fr.json
var contenuSante []byte

var maladiesFrancaises = chargerTraductionsSante()

func chargerTraductionsSante() map[string]string {
	var donnees map[string]string

	if err := json.Unmarshal(contenuSante, &donnees); err != nil {
		panic("Traductions santé invalides : " + err.Error())
	}

	return donnees
}

func MaladieFrancaise(nom string) (string, bool) {
	nom = strings.TrimSpace(nom)
	traduction, existe := maladiesFrancaises[nom]

	return traduction, existe
}
