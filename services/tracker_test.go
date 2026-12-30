package services

import (
	"errors"
	"math"
	"path/filepath"
	"testing"
	"time"
)

func TestTrackerCreationProfil(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "tracker.json")
	tracker := NouveauTracker(chemin)

	chien, err := tracker.AjouterChien("Ivan", "Bichon frisé", "2020-05-10")

	if err != nil {
		t.Fatal(err)
	}

	if chien.ID == "" || chien.Nom != "Ivan" {
		t.Fatal("Profil incorrect")
	}

	nouveauTracker := NouveauTracker(chemin)

	profil, err := nouveauTracker.Chien(chien.ID)

	if err != nil {
		t.Fatal(err)
	}

	if profil.Race != "Bichon frisé" {
		t.Fatal("La race n'a pas été sauvegardée")
	}
}

func TestTrackerProfilInvalide(t *testing.T) {
	tracker := NouveauTracker(filepath.Join(t.TempDir(), "tracker.json"))

	_, err := tracker.AjouterChien("", "Bichon frisé", "")

	if !errors.Is(err, ErrProfilInvalide) {
		t.Fatal("Un profil sans nom doit être refusé")
	}
}

func TestTrackerSuppressionProfil(t *testing.T) {
	tracker := NouveauTracker(filepath.Join(t.TempDir(), "tracker.json"))

	chien, err := tracker.AjouterChien("Ivan", "Bichon frisé", "")

	if err != nil {
		t.Fatal(err)
	}

	if err := tracker.SupprimerChien(chien.ID); err != nil {
		t.Fatal(err)
	}

	_, err = tracker.Chien(chien.ID)

	if !errors.Is(err, ErrChienIntrouvable) {
		t.Fatal("Le profil aurait dû être supprimé")
	}
}

func TestTrackerAjoutPoids(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "tracker.json")
	tracker := NouveauTracker(chemin)

	chien, err := tracker.AjouterChien("Ivan", "Bichon frisé", "2020-01-01")

	if err != nil {
		t.Fatal(err)
	}

	if err := tracker.AjouterPoids(chien.ID, 7, "2024-12-29"); err != nil {
		t.Fatal(err)
	}

	if err := tracker.AjouterPoids(chien.ID, 6, "2024-12-11"); err != nil {
		t.Fatal(err)
	}

	nouveauTracker := NouveauTracker(chemin)

	profil, err := nouveauTracker.Chien(chien.ID)

	if err != nil {
		t.Fatal(err)
	}

	if len(profil.Poids) != 2 {
		t.Fatal("Deux mesures étaient attendues")
	}

	if profil.Poids[0].Poids != 6 || profil.Poids[1].Poids != 7 {
		t.Fatal("Les mesures doivent être classées par date")
	}
}

func TestTrackerPoidsInvalide(t *testing.T) {
	tracker := NouveauTracker(filepath.Join(t.TempDir(), "tracker.json"))

	chien, err := tracker.AjouterChien("Ivan", "Bichon frisé", "2020-01-01")

	if err != nil {
		t.Fatal(err)
	}

	poidsInvalides := []float64{
		-5,
		0,
		math.NaN(),
		math.Inf(1),
	}

	for _, poids := range poidsInvalides {
		err := tracker.AjouterPoids(chien.ID, poids, "2024-12-29")

		if !errors.Is(err, ErrMesureInvalide) {
			t.Errorf("Le poids %v aurait dû être refusé", poids)
		}
	}
}

func TestTrackerDatePoidsInvalide(t *testing.T) {
	tracker := NouveauTracker(filepath.Join(t.TempDir(), "tracker.json"))

	chien, err := tracker.AjouterChien("Ivan", "Bichon frisé", "2020-01-01")

	if err != nil {
		t.Fatal(err)
	}

	demain := time.Now().AddDate(0, 0, 1).Format("2006-01-02")

	datesInvalides := []string{
		"2019-01-01",
		"date incorrecte",
		demain,
	}

	for _, date := range datesInvalides {
		err := tracker.AjouterPoids(chien.ID, 6, date)

		if !errors.Is(err, ErrMesureInvalide) {
			t.Errorf("La date %s aurait dû être refusée", date)
		}
	}
}

func TestTrackerSuppressionPoids(t *testing.T) {
	tracker := NouveauTracker(filepath.Join(t.TempDir(), "tracker.json"))

	chien, err := tracker.AjouterChien("Ivan", "Bichon frisé", "")

	if err != nil {
		t.Fatal(err)
	}

	if err := tracker.AjouterPoids(chien.ID, 6, "2024-12-29"); err != nil {
		t.Fatal(err)
	}

	profil, err := tracker.Chien(chien.ID)

	if err != nil {
		t.Fatal(err)
	}

	if len(profil.Poids) != 1 {
		t.Fatal("Une mesure était attendue")
	}

	if err := tracker.SupprimerPoids(chien.ID, profil.Poids[0].ID); err != nil {
		t.Fatal(err)
	}

	profil, err = tracker.Chien(chien.ID)

	if err != nil {
		t.Fatal(err)
	}

	if len(profil.Poids) != 0 {
		t.Fatal("La mesure aurait dû être supprimée")
	}
}

func TestTrackerSeparationProfils(t *testing.T) {
	tracker := NouveauTracker(filepath.Join(t.TempDir(), "tracker.json"))

	ivan, err := tracker.AjouterChien("Ivan", "Bichon frisé", "")

	if err != nil {
		t.Fatal(err)
	}

	autre, err := tracker.AjouterChien("Milo", "Labrador", "")

	if err != nil {
		t.Fatal(err)
	}

	if err := tracker.AjouterPoids(ivan.ID, 6, "2024-12-29"); err != nil {
		t.Fatal(err)
	}

	profil, err := tracker.Chien(autre.ID)

	if err != nil {
		t.Fatal(err)
	}

	if len(profil.Poids) != 0 {
		t.Fatal("Les pesées ne doivent pas être partagées entre les profils")
	}
}
