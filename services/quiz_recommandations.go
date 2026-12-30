package services

import (
	"fmt"
	"math"
	"sort"

	"petcarev2/models"
)

func poidsMoyenQuiz(race models.Race) (float64, bool) {
	intervalles := []models.Intervalle{
		race.Attributs.PoidsMale,
		race.Attributs.PoidsFemelle,
	}

	total := 0.0
	nombre := 0

	for _, intervalle := range intervalles {
		if intervalle.Min == nil || intervalle.Max == nil {
			continue
		}

		minimum := *intervalle.Min
		maximum := *intervalle.Max

		if math.IsNaN(minimum) || math.IsNaN(maximum) ||
			math.IsInf(minimum, 0) || math.IsInf(maximum, 0) ||
			minimum <= 0 || maximum < minimum {
			continue
		}

		total += (minimum + maximum) / 2
		nombre++
	}

	if nombre == 0 {
		return 0, false
	}

	return total / float64(nombre), true
}

func gabaritQuiz(poids float64) int {
	switch {
	case poids < 10:
		return 1
	case poids <= 25:
		return 2
	default:
		return 3
	}
}

func differenceQuiz(a, b int) int {
	difference := a - b

	if difference < 0 {
		return -difference
	}

	return difference
}

func analyserRaceQuiz(
	race models.Race,
	reponses models.ReponsesQuiz,
) (models.ResultatQuiz, bool) {

	resultat := models.ResultatQuiz{
		Race: race,
	}

	caracteristiques := race.Attributs.Caracteristiques
	donneesCompletes := true

	ajouterCritere := func(valeur *int, cible int, description string) {

		if valeur == nil || *valeur < 1 || *valeur > 5 {
			donneesCompletes = false
			return
		}

		resultat.Score += 4 - differenceQuiz(*valeur, cible)

		resultat.Explications = append(
			resultat.Explications,
			fmt.Sprintf("%s : %d/5 selon la Dog API.", description, *valeur),
		)
	}

	if reponses["logement"] == "appartement" {
		ajouterCritere(
			caracteristiques.Appartement,
			5,
			"Adaptation à la vie en appartement",
		)
	}

	switch reponses["rythme"] {
	case "calme":
		ajouterCritere(
			caracteristiques.Energie,
			2,
			"Niveau d'énergie",
		)

	case "modere":
		ajouterCritere(
			caracteristiques.Energie,
			3,
			"Niveau d'énergie",
		)

	case "actif":
		ajouterCritere(
			caracteristiques.Energie,
			4,
			"Niveau d'énergie",
		)
	}

	if reponses["famille"] == "oui" {
		ajouterCritere(
			caracteristiques.Enfants,
			5,
			"Sociabilité avec les enfants",
		)
	}

	if reponses["autres_chiens"] == "oui" {
		ajouterCritere(
			caracteristiques.Chiens,
			5,
			"Sociabilité avec les autres chiens",
		)
	}

	if reponses["entretien"] == "simple" {
		ajouterCritere(
			caracteristiques.Toilettage,
			1,
			"Besoins de toilettage",
		)
	}

	if reponses["poils"] == "faible" {
		ajouterCritere(
			caracteristiques.PertePoils,
			1,
			"Niveau de perte de poils",
		)
	}

	if reponses["experience"] == "debutant" {
		ajouterCritere(
			caracteristiques.Education,
			5,
			"Facilité d'éducation",
		)
	}

	if reponses["taille"] != "indifferent" {
		poids, disponible := poidsMoyenQuiz(race)

		if !disponible {
			donneesCompletes = false
		} else {
			cible := 0

			switch reponses["taille"] {
			case "petit":
				cible = 1
			case "moyen":
				cible = 2
			case "grand":
				cible = 3
			}

			difference := differenceQuiz(gabaritQuiz(poids), cible)

			resultat.Score += 4 - difference*2

			resultat.Explications = append(
				resultat.Explications,
				fmt.Sprintf(
					"Poids adulte moyen estimé à partir des intervalles de l'API : %.1f kg.",
					poids,
				),
			)
		}
	}

	return resultat, donneesCompletes
}

func RecommanderRaces(
	races []models.Race,
	reponses models.ReponsesQuiz,
) []models.ResultatQuiz {

	resultats := []models.ResultatQuiz{}

	if !ReponsesQuizValides(reponses) {
		return resultats
	}

	racesUtilisees := make(map[string]bool)

	for _, race := range races {

		if race.ID == "" || race.NomFrancais() == "" {
			continue
		}

		if racesUtilisees[race.ID] {
			continue
		}

		resultat, valide := analyserRaceQuiz(race, reponses)

		if !valide {
			continue
		}

		resultats = append(resultats, resultat)
		racesUtilisees[race.ID] = true
	}

	sort.SliceStable(resultats, func(i, j int) bool {

		if resultats[i].Score == resultats[j].Score {

			nomI := resultats[i].Race.NomFrancais()
			nomJ := resultats[j].Race.NomFrancais()

			if nomI == nomJ {
				return resultats[i].Race.ID < resultats[j].Race.ID
			}

			return nomI < nomJ
		}

		return resultats[i].Score > resultats[j].Score
	})

	if len(resultats) > 3 {
		resultats = resultats[:3]
	}

	return resultats
}
