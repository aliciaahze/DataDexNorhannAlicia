package traductions

import (
	_ "embed"
	"encoding/json"
)

//go:embed prevention_fr.json
var donneesPrevention []byte

type FichePreventionTraduite struct {
	Nom         string `json:"nom"`
	Description string `json:"description"`
	Empreinte   string `json:"empreinte"`
}

var cataloguePrevention = chargerPrevention()

func chargerPrevention() map[string]FichePreventionTraduite {
	var catalogue struct {
		Fiches map[string]FichePreventionTraduite `json:"fiches"`
	}

	if err := json.Unmarshal(donneesPrevention, &catalogue); err != nil {
		panic(err)
	}

	return catalogue.Fiches
}

func ChercherPrevention(id string, empreinte string) (FichePreventionTraduite, bool) {
	fiche, existe := cataloguePrevention[id]

	if !existe || fiche.Empreinte != empreinte {
		return FichePreventionTraduite{}, false
	}

	return fiche, true
}
