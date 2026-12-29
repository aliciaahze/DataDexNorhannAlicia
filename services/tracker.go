package services

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"petcarev2/models"
)

var ErrChienIntrouvable = errors.New("chien introuvable")
var ErrProfilInvalide = errors.New("profil invalide")

type Tracker struct {
	chemin string
	mutex  sync.Mutex
}

func NouveauTracker(chemin string) *Tracker {
	return &Tracker{
		chemin: chemin,
	}
}

func genererIDTracker() (string, error) {
	var octets [16]byte

	if _, err := rand.Read(octets[:]); err != nil {
		return "", err
	}

	return hex.EncodeToString(octets[:]), nil
}

func (t *Tracker) lire() ([]models.ChienPersonnel, error) {
	contenu, err := os.ReadFile(t.chemin)

	if errors.Is(err, os.ErrNotExist) {
		return []models.ChienPersonnel{}, nil
	}

	if err != nil {
		return nil, err
	}

	var chiens []models.ChienPersonnel

	if err := json.Unmarshal(contenu, &chiens); err != nil {
		return nil, fmt.Errorf("fichier tracker invalide : %w", err)
	}

	if chiens == nil {
		return nil, fmt.Errorf("les données du tracker sont invalides")
	}

	return chiens, nil
}

func (t *Tracker) enregistrer(chiens []models.ChienPersonnel) error {
	contenu, err := json.MarshalIndent(chiens, "", "    ")

	if err != nil {
		return err
	}

	dossier := filepath.Dir(t.chemin)

	if err := os.MkdirAll(dossier, 0700); err != nil {
		return err
	}

	fichier, err := os.CreateTemp(dossier, "tracker-*.tmp")

	if err != nil {
		return err
	}

	defer os.Remove(fichier.Name())

	if _, err := fichier.Write(contenu); err != nil {
		fichier.Close()
		return err
	}

	if err := fichier.Close(); err != nil {
		return err
	}

	return os.Rename(fichier.Name(), t.chemin)
}

func (t *Tracker) Chiens() ([]models.ChienPersonnel, error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	return t.lire()
}

func (t *Tracker) Chien(id string) (models.ChienPersonnel, error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	chiens, err := t.lire()

	if err != nil {
		return models.ChienPersonnel{}, err
	}

	for _, chien := range chiens {
		if chien.ID == id {
			return chien, nil
		}
	}

	return models.ChienPersonnel{}, ErrChienIntrouvable
}

func (t *Tracker) AjouterChien(nom, race, dateNaissance string) (models.ChienPersonnel, error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	nom = strings.TrimSpace(nom)
	race = strings.TrimSpace(race)
	dateNaissance = strings.TrimSpace(dateNaissance)

	if nom == "" || utf8.RuneCountInString(nom) > 80 {
		return models.ChienPersonnel{}, fmt.Errorf("%w : le nom du chien est invalide", ErrProfilInvalide)
	}

	if utf8.RuneCountInString(race) > 100 {
		return models.ChienPersonnel{}, fmt.Errorf("%w : le nom de la race est trop long", ErrProfilInvalide)
	}

	if dateNaissance != "" {
		_, err := time.Parse("2006-01-02", dateNaissance)

		if err != nil {
			return models.ChienPersonnel{}, fmt.Errorf("%w : la date de naissance est invalide", ErrProfilInvalide)
		}

		if dateNaissance > time.Now().Format("2006-01-02") {
			return models.ChienPersonnel{}, fmt.Errorf("%w : la date de naissance ne peut pas être dans le futur", ErrProfilInvalide)
		}
	}

	chiens, err := t.lire()

	if err != nil {
		return models.ChienPersonnel{}, err
	}

	id, err := genererIDTracker()

	if err != nil {
		return models.ChienPersonnel{}, err
	}

	chien := models.ChienPersonnel{
		ID:            id,
		Nom:           nom,
		Race:          race,
		DateNaissance: dateNaissance,
		Poids:         []models.MesurePoids{},
		Vaccinations:  []models.Vaccination{},
		Traitements:   []models.Traitement{},
		RendezVous:    []models.RendezVous{},
	}

	chiens = append(chiens, chien)

	if err := t.enregistrer(chiens); err != nil {
		return models.ChienPersonnel{}, err
	}

	return chien, nil
}

func (t *Tracker) SupprimerChien(id string) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	chiens, err := t.lire()

	if err != nil {
		return err
	}

	for i, chien := range chiens {
		if chien.ID == id {
			chiens = append(chiens[:i], chiens[i+1:]...)

			return t.enregistrer(chiens)
		}
	}

	return ErrChienIntrouvable
}
