package services

import (
	"testing"

	"petcarev2/models"
)

func entierQuizTest(valeur int) *int {
	return &valeur
}

func decimalQuizTest(valeur float64) *float64 {
	return &valeur
}

func reponsesQuizTest() models.ReponsesQuiz {
	return models.ReponsesQuiz{
		"logement":      "maison",
		"rythme":        "calme",
		"famille":       "non",
		"autres_chiens": "non",
		"entretien":     "indifferent",
		"poils":         "indifferent",
		"experience":    "experimente",
		"taille":        "indifferent",
	}
}

func raceQuizTest(id, nom string, energie int) models.Race {
	return models.Race{
		ID: id,
		Attributs: models.AttributsRace{
			Nom: nom,
			Caracteristiques: models.Caracteristiques{
				Energie: entierQuizTest(energie),
			},
		},
	}
}

func TestQuizReponsesValides(t *testing.T) {
	if !ReponsesQuizValides(reponsesQuizTest()) {
		t.Fatal("Les réponses devraient être valides")
	}
}

func TestQuizReponseManquante(t *testing.T) {
	reponses := reponsesQuizTest()

	delete(reponses, "logement")

	if ReponsesQuizValides(reponses) {
		t.Fatal("Une réponse manquante doit être refusée")
	}
}

func TestQuizReponseInvalide(t *testing.T) {
	reponses := reponsesQuizTest()

	reponses["rythme"] = "inconnu"

	if ReponsesQuizValides(reponses) {
		t.Fatal("Une réponse inconnue doit être refusée")
	}
}

func TestQuizClassement(t *testing.T) {
	races := []models.Race{
		raceQuizTest("1", "Race sportive", 5),
		raceQuizTest("2", "Race calme", 2),
		raceQuizTest("3", "Race modérée", 3),
	}

	resultats := RecommanderRaces(races, reponsesQuizTest())

	if len(resultats) != 3 {
		t.Fatal("Trois résultats étaient attendus")
	}

	if resultats[0].Race.ID != "2" {
		t.Fatal("La race calme devrait être classée première")
	}
}

func TestQuizProfilActif(t *testing.T) {
	reponses := reponsesQuizTest()
	reponses["rythme"] = "actif"

	races := []models.Race{
		raceQuizTest("1", "Race calme", 2),
		raceQuizTest("2", "Race active", 4),
	}

	resultats := RecommanderRaces(races, reponses)

	if len(resultats) != 2 {
		t.Fatal("Deux résultats étaient attendus")
	}

	if resultats[0].Race.ID != "2" {
		t.Fatal("La race active devrait être classée première")
	}
}

func TestQuizLimiteResultats(t *testing.T) {
	races := []models.Race{
		raceQuizTest("1", "Race A", 1),
		raceQuizTest("2", "Race B", 2),
		raceQuizTest("3", "Race C", 3),
		raceQuizTest("4", "Race D", 4),
		raceQuizTest("5", "Race E", 5),
	}

	resultats := RecommanderRaces(races, reponsesQuizTest())

	if len(resultats) != 3 {
		t.Fatal("Le classement doit être limité à trois races")
	}
}

func TestQuizDonneesManquantes(t *testing.T) {
	reponses := reponsesQuizTest()
	reponses["logement"] = "appartement"

	races := []models.Race{
		raceQuizTest("1", "Race incomplète", 2),
	}

	resultats := RecommanderRaces(races, reponses)

	if len(resultats) != 0 {
		t.Fatal("Les données manquantes ne doivent pas être inventées")
	}
}

func TestQuizGabarit(t *testing.T) {
	race := raceQuizTest("1", "Petite race", 2)

	race.Attributs.PoidsMale = models.Intervalle{
		Min: decimalQuizTest(5),
		Max: decimalQuizTest(7),
	}

	race.Attributs.PoidsFemelle = models.Intervalle{
		Min: decimalQuizTest(4),
		Max: decimalQuizTest(6),
	}

	poids, valide := poidsMoyenQuiz(race)

	if !valide || poids != 5.5 {
		t.Fatal("Le poids moyen calculé est incorrect")
	}

	if gabaritQuiz(poids) != 1 {
		t.Fatal("Le chien devrait appartenir au petit gabarit")
	}
}
