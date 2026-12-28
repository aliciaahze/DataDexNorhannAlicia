package services

import (
	"os"
	"testing"
)

func preparerTestFavoris(t *testing.T) {
	t.Helper()

	dossierInitial, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	dossierTemporaire := t.TempDir()

	if err := os.Chdir(dossierTemporaire); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := os.Chdir(dossierInitial); err != nil {
			t.Error(err)
		}
	})
}

func TestLireFavorisVides(t *testing.T) {
	preparerTestFavoris(t)

	favoris, err := LireFavoris()
	if err != nil {
		t.Fatal(err)
	}

	if len(favoris) != 0 {
		t.Error("La liste des favoris devrait être vide")
	}
}

func TestAjouterFavori(t *testing.T) {
	preparerTestFavoris(t)

	err := AjouterFavori("chien-1", "chien")
	if err != nil {
		t.Fatal(err)
	}

	favoris, err := LireFavoris()
	if err != nil {
		t.Fatal(err)
	}

	if !EstFavori(favoris, "chien-1", "chien") {
		t.Error("Le favori ajouté est introuvable")
	}
}

func TestFavoriDoublon(t *testing.T) {
	preparerTestFavoris(t)

	for i := 0; i < 2; i++ {
		if err := AjouterFavori("chien-1", "chien"); err != nil {
			t.Fatal(err)
		}
	}

	favoris, err := LireFavoris()
	if err != nil {
		t.Fatal(err)
	}

	if len(favoris) != 1 {
		t.Error("Un favori ne doit pas être ajouté deux fois")
	}
}

func TestSupprimerFavori(t *testing.T) {
	preparerTestFavoris(t)

	if err := AjouterFavori("chien-1", "chien"); err != nil {
		t.Fatal(err)
	}

	if err := AjouterFavori("chien-2", "chien"); err != nil {
		t.Fatal(err)
	}

	if err := SupprimerFavori("chien-1", "chien"); err != nil {
		t.Fatal(err)
	}

	favoris, err := LireFavoris()
	if err != nil {
		t.Fatal(err)
	}

	if EstFavori(favoris, "chien-1", "chien") {
		t.Error("Le favori aurait dû être supprimé")
	}

	if !EstFavori(favoris, "chien-2", "chien") {
		t.Error("Le deuxième favori aurait dû être conservé")
	}
}

func TestFavoriInvalide(t *testing.T) {
	preparerTestFavoris(t)

	if err := AjouterFavori("", "chien"); err == nil {
		t.Error("Un identifiant vide doit être refusé")
	}

	if err := AjouterFavori("animal-1", "chat"); err == nil {
		t.Error("Un type non autorisé doit être refusé")
	}
}

func TestFavorisJSONInvalide(t *testing.T) {
	preparerTestFavoris(t)

	if err := os.MkdirAll("data", 0755); err != nil {
		t.Fatal(err)
	}

	err := os.WriteFile("data/favoris.json", []byte("invalide"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := LireFavoris(); err == nil {
		t.Error("Un fichier JSON invalide doit produire une erreur")
	}
}
