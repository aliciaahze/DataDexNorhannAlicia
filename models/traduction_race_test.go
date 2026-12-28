package models

import "testing"

func TestTraductionDescription(t *testing.T) {
	race := Race{
		ID: "036feed0-da8a-42c9-ab9a-57449b530b13",
		Attributs: AttributsRace{
			Nom:         "Affenpinscher",
			Description: "The Affenpinscher is a small and playful breed of dog that was originally bred in Germany for hunting small game. They are intelligent, energetic, and affectionate, and make excellent companion dogs.",
		},
	}

	if race.DescriptionFrancaise() == "" {
		t.Error("La description française est introuvable")
	}

	if race.NomFrancais() != "Affenpinscher" {
		t.Error("Le nom de la race est incorrect")
	}

	race.Attributs.Description = "New description"

	if race.DescriptionFrancaise() != "" {
		t.Error("Une traduction obsolète ne doit pas être affichée")
	}
}

func TestTraductionPays(t *testing.T) {
	race := Race{
		Attributs: AttributsRace{
			Origine: Origine{
				Pays: "Germany",
			},
		},
	}

	if race.PaysFrancais() != "Allemagne" {
		t.Error("La traduction du pays est incorrecte")
	}
}

func TestTraductionTemperaments(t *testing.T) {
	race := Race{
		Attributs: AttributsRace{
			Caracteristiques: Caracteristiques{
				Temperament: []string{
					"intelligent",
					"loyal",
					"playful",
					"Loyal",
				},
			},
		},
	}

	resultat := race.TemperamentsFrancais()

	if len(resultat) != 3 {
		t.Fatal("Le nombre de tempéraments traduits est incorrect")
	}

	attendus := []string{
		"intelligent",
		"fidèle",
		"joueur",
	}

	for i, valeur := range attendus {
		if resultat[i] != valeur {
			t.Errorf("Attendu : %s, obtenu : %s", valeur, resultat[i])
		}
	}
}

func TestRaceSansTraduction(t *testing.T) {
	race := Race{
		ID: "inconnue",
		Attributs: AttributsRace{
			Nom: "Nouvelle race",
		},
	}

	if race.NomFrancais() != "Nouvelle race" {
		t.Error("Le nom original doit être conservé")
	}

	if race.DescriptionFrancaise() != "" {
		t.Error("Une traduction inexistante ne doit pas être inventée")
	}
}
