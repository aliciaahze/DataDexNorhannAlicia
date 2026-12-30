package handlers

import (
	"crypto/subtle"
	"errors"
	"log"
	"net/http"
	"net/url"
	"sort"
	"time"

	"petcarev2/models"
	"petcarev2/services"
)

type EntreeCarnet struct {
	ID           string
	Titre        string
	Date         string
	Informations []string
	Notes        string
}

type DonneesCarnet struct {
	DonneesPage
	Chien         models.ChienPersonnel
	Categorie     string
	TitreRubrique string
	Entrees       []EntreeCarnet
	Jeton         string
	Aujourdhui    string
	Erreur        string
}

func titreCarnet(categorie string) string {
	switch categorie {
	case "vaccinations":
		return "Vaccinations"

	case "traitements":
		return "Traitements"

	case "rendez-vous":
		return "Rendez-vous vétérinaires"

	default:
		return ""
	}
}

func (p *Pages) CarnetChien(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	switch r.Method {
	case http.MethodGet, http.MethodHead:
		p.afficherCarnet(
			w,
			r.URL.Query().Get("id"),
			r.URL.Query().Get("categorie"),
			http.StatusOK,
			"",
		)

	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, 8192)

		if err := r.ParseForm(); err != nil {
			p.afficherErreur(w, http.StatusBadRequest, "Formulaire invalide.")
			return
		}

		jeton := r.PostForm.Get("jeton")

		if subtle.ConstantTimeCompare([]byte(jeton), []byte(p.jetonTracker)) != 1 {
			p.afficherErreur(w, http.StatusForbidden, "Formulaire non autorisé.")
			return
		}

		id := r.PostForm.Get("id")
		categorie := r.PostForm.Get("categorie")
		action := r.PostForm.Get("action")

		if id == "" || titreCarnet(categorie) == "" {
			p.afficherErreur(w, http.StatusBadRequest, "Profil ou catégorie invalide.")
			return
		}

		var err error

		switch action {
		case "ajouter":
			switch categorie {
			case "vaccinations":
				err = p.tracker.AjouterVaccination(id, models.Vaccination{
					Nom:             r.PostForm.Get("nom"),
					DateVaccination: r.PostForm.Get("date"),
					DateRappel:      r.PostForm.Get("date_fin"),
					Notes:           r.PostForm.Get("notes"),
				})

			case "traitements":
				err = p.tracker.AjouterTraitement(id, models.Traitement{
					Nom:       r.PostForm.Get("nom"),
					DateDebut: r.PostForm.Get("date"),
					DateFin:   r.PostForm.Get("date_fin"),
					Notes:     r.PostForm.Get("notes"),
				})

			case "rendez-vous":
				err = p.tracker.AjouterRendezVous(id, models.RendezVous{
					Motif:       r.PostForm.Get("nom"),
					Date:        r.PostForm.Get("date"),
					Heure:       r.PostForm.Get("heure"),
					Veterinaire: r.PostForm.Get("veterinaire"),
					Notes:       r.PostForm.Get("notes"),
				})
			}

		case "supprimer":
			err = p.tracker.SupprimerEntreeCarnet(
				id,
				r.PostForm.Get("id_entree"),
				categorie,
			)

		default:
			p.afficherErreur(w, http.StatusBadRequest, "Action inconnue.")
			return
		}

		if errors.Is(err, services.ErrCarnetInvalide) {
			p.afficherCarnet(
				w,
				id,
				categorie,
				http.StatusBadRequest,
				"Vérifiez les informations saisies et la cohérence des dates.",
			)
			return
		}

		if errors.Is(err, services.ErrChienIntrouvable) ||
			errors.Is(err, services.ErrEntreeCarnetIntrouvable) {
			p.afficherErreur(w, http.StatusNotFound, "Profil ou information introuvable.")
			return
		}

		if err != nil {
			log.Printf("Tracker - carnet : %v", err)
			p.afficherErreur(w, http.StatusInternalServerError, "Impossible de modifier le carnet.")
			return
		}

		parametres := url.Values{
			"id":        {id},
			"categorie": {categorie},
		}

		http.Redirect(
			w,
			r,
			"/mon-chien/carnet?"+parametres.Encode(),
			http.StatusSeeOther,
		)

	default:
		w.Header().Set("Allow", "GET, HEAD, POST")
		p.afficherErreur(w, http.StatusMethodNotAllowed, "Action non autorisée.")
	}
}

func (p *Pages) afficherCarnet(w http.ResponseWriter, id, categorie string, code int, message string) {
	titre := titreCarnet(categorie)

	if titre == "" || id == "" {
		p.afficherErreur(w, http.StatusBadRequest, "Profil ou catégorie invalide.")
		return
	}

	chien, err := p.tracker.Chien(id)

	if errors.Is(err, services.ErrChienIntrouvable) {
		p.afficherErreur(w, http.StatusNotFound, "Ce profil n'existe pas.")
		return
	}

	if err != nil {
		log.Printf("Tracker - carnet : %v", err)
		p.afficherErreur(w, http.StatusInternalServerError, "Impossible de charger le carnet.")
		return
	}

	donnees := DonneesCarnet{
		DonneesPage: DonneesPage{
			Titre:        titre + " - " + chien.Nom,
			Page:         "tracker",
			StyleTracker: true,
		},
		Chien:         chien,
		Categorie:     categorie,
		TitreRubrique: titre,
		Jeton:         p.jetonTracker,
		Aujourdhui:    time.Now().Format("2006-01-02"),
		Erreur:        message,
	}

	switch categorie {
	case "vaccinations":
		for _, vaccin := range chien.Vaccinations {
			entree := EntreeCarnet{
				ID:           vaccin.ID,
				Titre:        vaccin.Nom,
				Date:         vaccin.DateVaccination,
				Notes:        vaccin.Notes,
				Informations: []string{"Vaccination : " + vaccin.DateVaccination},
			}

			if vaccin.DateRappel != "" {
				entree.Informations = append(
					entree.Informations,
					"Prochain rappel : "+vaccin.DateRappel,
				)
			}

			donnees.Entrees = append(donnees.Entrees, entree)
		}

	case "traitements":
		for _, traitement := range chien.Traitements {
			entree := EntreeCarnet{
				ID:           traitement.ID,
				Titre:        traitement.Nom,
				Date:         traitement.DateDebut,
				Notes:        traitement.Notes,
				Informations: []string{"Début : " + traitement.DateDebut},
			}

			if traitement.DateFin != "" {
				entree.Informations = append(
					entree.Informations,
					"Fin : "+traitement.DateFin,
				)
			}

			donnees.Entrees = append(donnees.Entrees, entree)
		}

	case "rendez-vous":
		for _, rendezVous := range chien.RendezVous {
			entree := EntreeCarnet{
				ID:           rendezVous.ID,
				Titre:        rendezVous.Motif,
				Date:         rendezVous.Date,
				Notes:        rendezVous.Notes,
				Informations: []string{"Date : " + rendezVous.Date},
			}

			if rendezVous.Heure != "" {
				entree.Informations = append(
					entree.Informations,
					"Heure : "+rendezVous.Heure,
				)
			}

			if rendezVous.Veterinaire != "" {
				entree.Informations = append(
					entree.Informations,
					"Vétérinaire : "+rendezVous.Veterinaire,
				)
			}

			donnees.Entrees = append(donnees.Entrees, entree)
		}
	}

	sort.SliceStable(donnees.Entrees, func(i, j int) bool {
		return donnees.Entrees[i].Date > donnees.Entrees[j].Date
	})

	p.afficher(w, p.carnetPage, code, donnees)
}
