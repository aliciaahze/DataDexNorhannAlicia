package handlers

import (
	"crypto/subtle"
	"errors"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"petcarev2/models"
	"petcarev2/services"
)

type BarrePoids struct {
	Date    string
	Poids   float64
	Hauteur float64
}

type DonneesPoids struct {
	DonneesPage
	Chien            models.ChienPersonnel
	Historique       []models.MesurePoids
	Graphique        []BarrePoids
	Derniere         *models.MesurePoids
	MaximumGraphique float64
	Aujourdhui       string
	Jeton            string
	Erreur           string
}

func (p *Pages) PoidsChien(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	switch r.Method {
	case http.MethodGet, http.MethodHead:
		p.afficherPoidsChien(w, r.URL.Query().Get("id"), http.StatusOK, "")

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

		if id == "" {
			p.afficherErreur(w, http.StatusBadRequest, "Aucun chien sélectionné.")
			return
		}

		var err error

		switch r.PostForm.Get("action") {
		case "ajouter":
			valeur := strings.ReplaceAll(r.PostForm.Get("poids"), ",", ".")

			poids, erreur := strconv.ParseFloat(valeur, 64)

			if erreur != nil {
				p.afficherPoidsChien(w, id, http.StatusBadRequest, "Le poids saisi est invalide.")
				return
			}

			err = p.tracker.AjouterPoids(
				id,
				poids,
				r.PostForm.Get("date"),
			)

		case "supprimer":
			err = p.tracker.SupprimerPoids(
				id,
				r.PostForm.Get("id_mesure"),
			)

		default:
			p.afficherErreur(w, http.StatusBadRequest, "Action inconnue.")
			return
		}

		if errors.Is(err, services.ErrMesureInvalide) {
			p.afficherPoidsChien(w, id, http.StatusBadRequest, err.Error())
			return
		}

		if errors.Is(err, services.ErrChienIntrouvable) ||
			errors.Is(err, services.ErrMesureIntrouvable) {
			p.afficherErreur(w, http.StatusNotFound, "Profil ou mesure introuvable.")
			return
		}

		if err != nil {
			log.Printf("Tracker - poids : %v", err)
			p.afficherErreur(w, http.StatusInternalServerError, "Impossible de modifier les mesures.")
			return
		}

		http.Redirect(
			w,
			r,
			"/mon-chien/poids?id="+url.QueryEscape(id),
			http.StatusSeeOther,
		)

	default:
		w.Header().Set("Allow", "GET, HEAD, POST")
		p.afficherErreur(w, http.StatusMethodNotAllowed, "Action non autorisée.")
	}
}

func (p *Pages) afficherPoidsChien(w http.ResponseWriter, id string, code int, message string) {
	if id == "" {
		p.afficherErreur(w, http.StatusBadRequest, "Aucun chien sélectionné.")
		return
	}

	chien, err := p.tracker.Chien(id)

	if errors.Is(err, services.ErrChienIntrouvable) {
		p.afficherErreur(w, http.StatusNotFound, "Ce profil n'existe pas.")
		return
	}

	if err != nil {
		log.Printf("Tracker - poids : %v", err)
		p.afficherErreur(w, http.StatusInternalServerError, "Impossible de charger les mesures.")
		return
	}

	mesures := append([]models.MesurePoids(nil), chien.Poids...)

	sort.SliceStable(mesures, func(i, j int) bool {
		return mesures[i].Date < mesures[j].Date
	})

	donnees := DonneesPoids{
		DonneesPage: DonneesPage{
			Titre:        "Suivi du poids - " + chien.Nom,
			Page:         "tracker",
			StyleTracker: true,
		},
		Chien:      chien,
		Jeton:      p.jetonTracker,
		Aujourdhui: time.Now().Format("2006-01-02"),
		Erreur:     message,
	}

	if len(mesures) > 0 {
		derniere := mesures[len(mesures)-1]
		donnees.Derniere = &derniere
	}

	graphique := mesures

	if len(graphique) > 12 {
		graphique = graphique[len(graphique)-12:]
	}

	for _, mesure := range graphique {
		if mesure.Poids > donnees.MaximumGraphique {
			donnees.MaximumGraphique = mesure.Poids
		}
	}

	if donnees.MaximumGraphique > 0 {
		for _, mesure := range graphique {
			donnees.Graphique = append(donnees.Graphique, BarrePoids{
				Date:    mesure.Date,
				Poids:   mesure.Poids,
				Hauteur: mesure.Poids / donnees.MaximumGraphique * 100,
			})
		}
	}

	for i := len(mesures) - 1; i >= 0; i-- {
		donnees.Historique = append(donnees.Historique, mesures[i])
	}

	p.afficher(w, p.poidsPage, code, donnees)
}
