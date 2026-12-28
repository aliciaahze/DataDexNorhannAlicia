package services

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type Favori struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

const fichierFavoris = "data/favoris.json"

var mutexFavoris sync.Mutex

func lireFavoris() ([]Favori, error) {
	donnees, err := os.ReadFile(fichierFavoris)

	if os.IsNotExist(err) {
		return []Favori{}, nil
	}

	if err != nil {
		return nil, err
	}

	favoris := []Favori{}

	err = json.Unmarshal(donnees, &favoris)

	if err != nil {
		return nil, err
	}

	if favoris == nil {
		favoris = []Favori{}
	}

	return favoris, nil
}

func enregistrerFavoris(favoris []Favori) error {
	err := os.MkdirAll(filepath.Dir(fichierFavoris), 0755)

	if err != nil {
		return err
	}

	donnees, err := json.MarshalIndent(favoris, "", "    ")

	if err != nil {
		return err
	}

	temporaire := fichierFavoris + ".tmp"

	err = os.WriteFile(temporaire, donnees, 0644)

	if err != nil {
		return err
	}

	defer os.Remove(temporaire)

	return os.Rename(temporaire, fichierFavoris)
}

func LireFavoris() ([]Favori, error) {
	mutexFavoris.Lock()
	defer mutexFavoris.Unlock()

	return lireFavoris()
}

func EstFavori(favoris []Favori, id string, typeFavori string) bool {
	for _, favori := range favoris {
		if favori.ID == id && favori.Type == typeFavori {
			return true
		}
	}

	return false
}

func AjouterFavori(id string, typeFavori string) error {
	if id == "" || typeFavori != "chien" {
		return errors.New("favori invalide")
	}

	mutexFavoris.Lock()
	defer mutexFavoris.Unlock()

	favoris, err := lireFavoris()

	if err != nil {
		return err
	}

	if EstFavori(favoris, id, typeFavori) {
		return nil
	}

	favoris = append(favoris, Favori{
		ID:   id,
		Type: typeFavori,
	})

	return enregistrerFavoris(favoris)
}

func SupprimerFavori(id string, typeFavori string) error {
	mutexFavoris.Lock()
	defer mutexFavoris.Unlock()

	favoris, err := lireFavoris()

	if err != nil {
		return err
	}

	for i, favori := range favoris {
		if favori.ID == id && favori.Type == typeFavori {
			favoris = append(favoris[:i], favoris[i+1:]...)
			return enregistrerFavoris(favoris)
		}
	}

	return nil
}
