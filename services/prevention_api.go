package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"

	"petcarev2/models"
)

const URLBioVet = "https://cdn.jsdelivr.net/gh/Bio-Vet/pet-food-safety@main/data/items.json"

type PreventionAPI struct {
	url    string
	client *http.Client
}

func NouvellePreventionAPI(url string) *PreventionAPI {
	if url == "" {
		url = URLBioVet
	}

	return &PreventionAPI{
		url: url,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (a *PreventionAPI) Fiches(ctx context.Context) ([]models.FichePrevention, error) {
	requete, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		a.url,
		nil,
	)

	if err != nil {
		return nil, err
	}

	requete.Header.Set("Accept", "application/json")
	requete.Header.Set("User-Agent", "PETCARE/3.0 (Projet etudiant Ynov)")

	reponse, err := a.client.Do(requete)

	if err != nil {
		return nil, err
	}

	defer reponse.Body.Close()

	if reponse.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"BioVet : erreur HTTP %d",
			reponse.StatusCode,
		)
	}

	const tailleMax = 4 * 1024 * 1024

	donnees, err := io.ReadAll(
		io.LimitReader(reponse.Body, tailleMax+1),
	)

	if err != nil {
		return nil, err
	}

	if len(donnees) > tailleMax {
		return nil, errors.New("réponse BioVet trop volumineuse")
	}

	var catalogue models.ReponseBioVet

	if err := json.Unmarshal(donnees, &catalogue); err != nil {
		return nil, err
	}

	if len(catalogue.Items) == 0 {
		return nil, errors.New("catalogue BioVet vide ou invalide")
	}

	if catalogue.Meta.Licence != "CC-BY-4.0" {
		return nil, errors.New("licence BioVet inattendue")
	}

	fiches := make([]models.FichePrevention, 0)
	identifiants := make(map[string]bool)

	for _, element := range catalogue.Items {
		if element.ID == "" || identifiants[element.ID] {
			continue
		}

		fiche, valide := element.FicheFrancaise()

		if valide {
			fiches = append(fiches, fiche)
			identifiants[element.ID] = true
		}
	}

	if len(fiches) == 0 {
		return nil, errors.New("aucune fiche de prévention compatible")
	}

	sort.Slice(fiches, func(i, j int) bool {
		return fiches[i].Nom < fiches[j].Nom
	})

	return fiches, nil
}
