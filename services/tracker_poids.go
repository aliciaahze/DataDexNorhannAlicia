package services

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"petcarev2/models"
)

var ErrMesureInvalide = errors.New("mesure invalide")

var ErrMesureIntrouvable = errors.New("mesure introuvable")

func (t *Tracker) modifierChien(id string, modification func(*models.ChienPersonnel) error) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	chiens, err := t.lire()

	if err != nil {
		return err
	}

	for i := range chiens {
		if chiens[i].ID == id {
			if err := modification(&chiens[i]); err != nil {
				return err
			}

			return t.enregistrer(chiens)
		}
	}

	return ErrChienIntrouvable
}

func (t *Tracker) AjouterPoids(id string, poids float64, date string) error {
	date = strings.TrimSpace(date)

	if math.IsNaN(poids) || math.IsInf(poids, 0) || poids <= 0 {
		return fmt.Errorf("%w : le poids doit être un nombre positif", ErrMesureInvalide)
	}

	if _, err := time.Parse("2006-01-02", date); err != nil {
		return fmt.Errorf("%w : la date est invalide", ErrMesureInvalide)
	}

	if date > time.Now().Format("2006-01-02") {
		return fmt.Errorf("%w : la date ne peut pas être dans le futur", ErrMesureInvalide)
	}

	idMesure, err := genererIDTracker()

	if err != nil {
		return err
	}

	return t.modifierChien(id, func(chien *models.ChienPersonnel) error {
		if chien.DateNaissance != "" && date < chien.DateNaissance {
			return fmt.Errorf("%w : la mesure précède la naissance du chien", ErrMesureInvalide)
		}

		chien.Poids = append(chien.Poids, models.MesurePoids{
			ID:    idMesure,
			Poids: poids,
			Date:  date,
		})

		sort.SliceStable(chien.Poids, func(i, j int) bool {
			return chien.Poids[i].Date < chien.Poids[j].Date
		})

		return nil
	})
}

func (t *Tracker) SupprimerPoids(idChien, idMesure string) error {
	return t.modifierChien(idChien, func(chien *models.ChienPersonnel) error {
		for i, mesure := range chien.Poids {
			if mesure.ID == idMesure {
				chien.Poids = append(chien.Poids[:i], chien.Poids[i+1:]...)
				return nil
			}
		}

		return ErrMesureIntrouvable
	})
}
