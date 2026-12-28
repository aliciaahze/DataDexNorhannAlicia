package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"petcarev2/models"
	"petcarev2/services"
)

type DonneesFavoris struct {
	DonneesPage
	Races        []models.Race
	Introuvables []string
	Total        int
}

var formatIDFavori = regexp.MustCompile(
	`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`,
)

func chargerFavoris() (map[string]bool, error) {
	favoris, err := services.LireFavoris()

	if err != nil {
		return nil, err
	}

	resultat := make(map[string]bool)

	for _, favori := range favoris {
		if favori.Type == "chien" {
			resultat[favori.ID] = true
		}
	}

	return resultat, nil
}

func (p *Pages) GererFavori(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		p.afficherErreur(w, http.StatusMethodNotAllowed, "Méthode non autorisée.")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 8192)

	if err := r.ParseForm(); err != nil {
		p.afficherErreur(w, http.StatusBadRequest, "Formulaire invalide.")
		return
	}

	id := r.FormValue("id")
	action := r.FormValue("action")
	retour := r.FormValue("retour")

	if !formatIDFavori.MatchString(id) {
		p.afficherErreur(w, http.StatusBadRequest, "Identifiant invalide.")
		return
	}

	var err error

	switch action {
	case "ajouter":
		ctx, annuler := context.WithTimeout(r.Context(), 10*time.Second)
		defer annuler()

		_, err = p.api.Race(ctx, id)

		if errors.Is(err, services.ErrRaceIntrouvable) {
			p.afficherErreur(w, http.StatusNotFound, "Cette race n'existe pas.")
			return
		}

		if err != nil {
			p.afficherErreur(w, http.StatusServiceUnavailable, "La race est momentanément indisponible.")
			return
		}

		err = services.AjouterFavori(id, "chien")

	case "supprimer":
		err = services.SupprimerFavori(id, "chien")

	default:
		p.afficherErreur(w, http.StatusBadRequest, "Action invalide.")
		return
	}

	if err != nil {
		log.Printf("Erreur favoris : %v", err)
		p.afficherErreur(w, http.StatusInternalServerError, "Impossible de modifier les favoris.")
		return
	}

	http.Redirect(w, r, retourFavoris(retour), http.StatusSeeOther)
}

func retourFavoris(retour string) string {
	adresse, err := url.Parse(retour)

	if err != nil || adresse.IsAbs() || adresse.Host != "" {
		return "/favoris"
	}

	switch adresse.Path {
	case "/chiens", "/chien", "/favoris":
		return adresse.RequestURI()
	default:
		return "/favoris"
	}
}

func (p *Pages) FavorisPage(w http.ResponseWriter, r *http.Request) {
	if !p.autoriserLecture(w, r) {
		return
	}

	favoris, err := services.LireFavoris()

	if err != nil {
		p.afficherErreur(w, http.StatusInternalServerError, "Impossible de charger les favoris.")
		return
	}

	donnees := DonneesFavoris{
		DonneesPage: DonneesPage{
			Titre:       "Mes favoris",
			Page:        "favoris",
			StyleChiens: true,
		},
	}

	if len(favoris) == 0 {
		p.afficher(w, p.favoris, http.StatusOK, donnees)
		return
	}

	ctx, annuler := context.WithTimeout(r.Context(), 15*time.Second)
	defer annuler()

	races, err := p.api.Races(ctx)

	if err != nil {
		p.afficherErreur(w, http.StatusServiceUnavailable, "Les races sont momentanément indisponibles.")
		return
	}

	racesParID := make(map[string]models.Race)

	for _, race := range races {
		racesParID[race.ID] = race
	}

	for _, favori := range favoris {
		if favori.Type != "chien" {
			continue
		}

		donnees.Total++

		race, existe := racesParID[favori.ID]

		if existe {
			donnees.Races = append(donnees.Races, race)
		} else {
			donnees.Introuvables = append(donnees.Introuvables, favori.ID)
		}
	}

	p.afficher(w, p.favoris, http.StatusOK, donnees)
}
