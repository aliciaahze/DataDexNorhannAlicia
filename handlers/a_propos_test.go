package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPropos(t *testing.T) {
	pages, err := NouvellesPages("../templates")

	if err != nil {
		t.Fatal(err)
	}

	reponse := httptest.NewRecorder()

	pages.APropos(
		reponse,
		httptest.NewRequest(http.MethodGet, "/a-propos", nil),
	)

	if reponse.Code != http.StatusOK {
		t.Fatal("Impossible d'afficher la page À propos")
	}

	contenu := reponse.Body.String()

	textesAttendus := []string{
		"À propos de PETCARE",
		"Questions fréquentes",
		"Norhann",
		"Alicia",
		"Dog API",
		"BioVet",
		"Breed Health Score",
		"<footer>",
	}

	for _, texte := range textesAttendus {
		if !strings.Contains(contenu, texte) {
			t.Errorf("Élément absent : %s", texte)
		}
	}
}

func TestAProposMethodeInvalide(t *testing.T) {
	pages, err := NouvellesPages("../templates")

	if err != nil {
		t.Fatal(err)
	}

	reponse := httptest.NewRecorder()

	pages.APropos(
		reponse,
		httptest.NewRequest(http.MethodPost, "/a-propos", nil),
	)

	if reponse.Code != http.StatusMethodNotAllowed {
		t.Fatal("La méthode POST doit être refusée")
	}
}
