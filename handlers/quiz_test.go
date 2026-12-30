package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func envoyerFormulaireQuiz(
	pages *Pages,
	formulaire url.Values,
) *httptest.ResponseRecorder {

	requete := httptest.NewRequest(
		http.MethodPost,
		"/quiz",
		strings.NewReader(formulaire.Encode()),
	)

	requete.Header.Set(
		"Content-Type",
		"application/x-www-form-urlencoded",
	)

	reponse := httptest.NewRecorder()

	pages.Quiz(reponse, requete)

	return reponse
}

func TestAffichageQuiz(t *testing.T) {
	pages, err := NouvellesPages("../templates")

	if err != nil {
		t.Fatal(err)
	}

	reponse := httptest.NewRecorder()

	pages.Quiz(
		reponse,
		httptest.NewRequest(http.MethodGet, "/quiz", nil),
	)

	if reponse.Code != http.StatusOK {
		t.Fatal("Impossible d'afficher le quiz")
	}

	if !strings.Contains(reponse.Body.String(), "Question 1 sur 8") {
		t.Fatal("La première question est absente")
	}
}

func TestQuizQuestionSuivante(t *testing.T) {
	pages, err := NouvellesPages("../templates")

	if err != nil {
		t.Fatal(err)
	}

	reponse := envoyerFormulaireQuiz(pages, url.Values{
		"etape":    {"1"},
		"action":   {"suivant"},
		"logement": {"appartement"},
	})

	if reponse.Code != http.StatusOK {
		t.Fatal("Impossible de passer à la question suivante")
	}

	if !strings.Contains(reponse.Body.String(), "Question 2 sur 8") {
		t.Fatal("La deuxième question est absente")
	}
}

func TestQuizQuestionPrecedente(t *testing.T) {
	pages, err := NouvellesPages("../templates")

	if err != nil {
		t.Fatal(err)
	}

	reponse := envoyerFormulaireQuiz(pages, url.Values{
		"etape":    {"2"},
		"action":   {"precedent"},
		"logement": {"appartement"},
		"rythme":   {"calme"},
	})

	if reponse.Code != http.StatusOK {
		t.Fatal("Impossible de revenir à la question précédente")
	}

	if !strings.Contains(reponse.Body.String(), "Question 1 sur 8") {
		t.Fatal("Le retour à la première question a échoué")
	}

	if !strings.Contains(reponse.Body.String(), "checked") {
		t.Fatal("La réponse précédente n'a pas été conservée")
	}
}

func TestQuizEtapeInvalide(t *testing.T) {
	pages, err := NouvellesPages("../templates")

	if err != nil {
		t.Fatal(err)
	}

	reponse := envoyerFormulaireQuiz(pages, url.Values{
		"etape":  {"99"},
		"action": {"suivant"},
	})

	if reponse.Code != http.StatusBadRequest {
		t.Fatal("Une étape invalide doit être refusée")
	}
}

func TestQuizSansReponse(t *testing.T) {
	pages, err := NouvellesPages("../templates")

	if err != nil {
		t.Fatal(err)
	}

	reponse := envoyerFormulaireQuiz(pages, url.Values{
		"etape":  {"1"},
		"action": {"suivant"},
	})

	if reponse.Code != http.StatusBadRequest {
		t.Fatal("Une réponse manquante doit être refusée")
	}
}

func formulaireQuizComplet() url.Values {
	return url.Values{
		"etape":         {"8"},
		"action":        {"terminer"},
		"logement":      {"maison"},
		"rythme":        {"actif"},
		"famille":       {"non"},
		"autres_chiens": {"non"},
		"entretien":     {"indifferent"},
		"poils":         {"indifferent"},
		"experience":    {"experimente"},
		"taille":        {"indifferent"},
	}
}

func TestQuizResultats(t *testing.T) {
	pages, err := NouvellesPages("../templates")

	if err != nil {
		t.Fatal(err)
	}

	pages.api = donneesTestChiens(t)

	reponse := envoyerFormulaireQuiz(pages, formulaireQuizComplet())

	if reponse.Code != http.StatusOK {
		t.Fatal("Impossible d'afficher les résultats")
	}

	if !strings.Contains(reponse.Body.String(), "Les races à découvrir") {
		t.Fatal("La page de résultats est absente")
	}

	if !strings.Contains(reponse.Body.String(), "Beagle") {
		t.Fatal("Une race attendue est absente des résultats")
	}
}

func TestQuizAPIIndisponible(t *testing.T) {
	pages, err := NouvellesPages("../templates")

	if err != nil {
		t.Fatal(err)
	}

	pages.api = apiTestChiens{
		erreur: errors.New("API indisponible"),
	}

	reponse := envoyerFormulaireQuiz(pages, formulaireQuizComplet())

	if reponse.Code != http.StatusServiceUnavailable {
		t.Fatal("La panne de l'API doit être gérée")
	}

	if !strings.Contains(reponse.Body.String(), "momentanément indisponible") {
		t.Fatal("Le message d'indisponibilité est absent")
	}
}
