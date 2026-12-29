package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestPreventionAPI(t *testing.T) {
	serveur := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			w.Write([]byte(`{
				"meta": {
					"version": "1.6.0",
					"license": "CC-BY-4.0"
				},
				"items": [
					{
						"id": "grapes-raisins",
						"category": "food",
						"names": {
							"en": ["grapes", "raisins"]
						},
						"verdicts": {
							"dog": "danger"
						},
						"notes": {
							"en": "Even a small amount can cause acute kidney failure in dogs and cats. No safe dose is known — any amount is dangerous. For rabbits and rodents only as a rare sugary treat."
						},
						"sources": [
							"https://www.aspca.org/pet-care/aspca-poison-control/people-foods-avoid-feeding-your-pets",
							"https://bio.vet/wiki/voprosy/sobaki/mozhno-li-sobake-yagody/",
							"https://www.merckvetmanual.com/toxicology/food-hazards/grape-raisin-and-tamarind-vitis-spp-tamarindus-spp-toxicosis-in-dogs"
						],
						"evidence": "consensus"
					},
					{
						"id": "wheat",
						"category": "food",
						"verdicts": {
							"dog": "caution"
						},
						"evidence": "pending"
					}
				]
			}`))
		},
	))

	defer serveur.Close()

	api := NouvellePreventionAPI(serveur.URL)

	fiches, err := api.Fiches(context.Background())

	if err != nil {
		t.Fatal(err)
	}

	if len(fiches) != 1 {
		t.Fatal("Une seule fiche compatible était attendue")
	}

	if fiches[0].Nom != "Raisin frais et raisin sec" {
		t.Error("La traduction est incorrecte")
	}

	if fiches[0].Verdict != "danger" {
		t.Error("La classification est incorrecte")
	}
}

func TestPreventionAPIIndisponible(t *testing.T) {
	serveur := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		},
	))

	defer serveur.Close()

	api := NouvellePreventionAPI(serveur.URL)

	if _, err := api.Fiches(context.Background()); err == nil {
		t.Error("Une erreur HTTP était attendue")
	}
}

func TestPreventionJSONInvalide(t *testing.T) {
	serveur := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("JSON invalide"))
		},
	))

	defer serveur.Close()

	api := NouvellePreventionAPI(serveur.URL)

	if _, err := api.Fiches(context.Background()); err == nil {
		t.Error("Une erreur de lecture JSON était attendue")
	}
}

func TestBioVetEnDirect(t *testing.T) {
	if os.Getenv("PETCARE_TEST_BIOVET") != "1" {
		t.Skip("Test réseau désactivé")
	}

	api := NouvellePreventionAPI(URLBioVet)

	fiches, err := api.Fiches(context.Background())

	if err != nil {
		t.Fatal(err)
	}

	t.Logf("%d fiches françaises récupérées depuis BioVet", len(fiches))
}
