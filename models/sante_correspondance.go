package models

import "strings"

var correspondancesSante = map[string]string{
	"Perro de Presa Canario":       "Presa Canario",
	"Saint Bernard":                "St Bernard",
	"Anatolian Shepherd Dog":       "Anatolian Shepherd",
	"Chinese Shar-Pei":             "Chinese Shar Pei",
	"Flat-Coated Retriever":        "Flat Coated Retriever",
	"Curly-Coated Retriever":       "Curly Coated Retriever",
	"Manchester Terrier (Toy)":     "Toy Manchester Terrier",
	"Petit Basset Griffon Vendéen": "Petit Basset Griffon Vendeen",
	"Löwchen":                      "Lowchen",
}

func TrouverRaceSante(nom string, catalogue []RaceSante) (RaceSante, bool) {
	nom = strings.TrimSpace(nom)

	if correspondance, existe := correspondancesSante[nom]; existe {
		nom = correspondance
	}

	var resultat RaceSante
	nombre := 0

	for _, race := range catalogue {
		if strings.EqualFold(race.Nom, nom) {
			resultat = race
			nombre++
		}
	}

	return resultat, nombre == 1
}
