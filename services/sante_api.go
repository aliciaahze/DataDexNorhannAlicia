package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"petcarev2/models"
)

const URLSante = "https://breedhealthscore.com/api/breeds.json"

type SanteAPI struct {
	url         string
	client      *http.Client
	mutex       sync.Mutex
	cache       []models.RaceSante
	derniereMaj time.Time
}

func NouvelleSanteAPI(url string) *SanteAPI {
	return &SanteAPI{
		url: url,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (api *SanteAPI) Catalogue(ctx context.Context) ([]models.RaceSante, error) {
	api.mutex.Lock()
	defer api.mutex.Unlock()

	if api.cache != nil && time.Since(api.derniereMaj) < time.Hour {
		return api.cache, nil
	}

	requete, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		api.url,
		nil,
	)
	if err != nil {
		return nil, err
	}

	requete.Header.Set("Accept", "application/json")
	requete.Header.Set("User-Agent", "PETCARE/1.0 (Projet etudiant Ynov)")

	reponse, err := api.client.Do(requete)
	if err != nil {
		return nil, err
	}
	defer reponse.Body.Close()

	if reponse.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"erreur API santé : %s",
			reponse.Status,
		)
	}

	const tailleMax = 2 * 1024 * 1024

	contenu, err := io.ReadAll(
		io.LimitReader(reponse.Body, tailleMax+1),
	)
	if err != nil {
		return nil, err
	}

	if len(contenu) > tailleMax {
		return nil, fmt.Errorf("réponse API santé trop volumineuse")
	}

	var donnees models.ReponseSante

	if err := json.Unmarshal(contenu, &donnees); err != nil {
		return nil, fmt.Errorf("JSON santé invalide : %w", err)
	}

	if donnees.Dataset != "breed-health-score" ||
		donnees.Licence != "CC-BY-4.0" {
		return nil, fmt.Errorf("source ou licence API santé inattendue")
	}

	if len(donnees.Races) == 0 || donnees.Total != len(donnees.Races) {
		return nil, fmt.Errorf("catalogue santé vide ou incomplet")
	}

	races := make([]models.RaceSante, 0, len(donnees.Races))

	for _, race := range donnees.Races {
		race.Nom = strings.TrimSpace(race.Nom)
		race.Slug = strings.TrimSpace(race.Slug)

		if race.Nom == "" || race.Slug == "" {
			continue
		}

		races = append(races, race)
	}

	if len(races) == 0 {
		return nil, fmt.Errorf("aucune race valide dans le catalogue santé")
	}

	api.cache = races
	api.derniereMaj = time.Now()

	return races, nil
}
