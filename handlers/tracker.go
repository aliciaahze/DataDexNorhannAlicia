package handlers

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"net/url"

	"petcarev2/models"
	"petcarev2/services"
)

type DonneesTracker struct {
	DonneesPage
	Chiens          []models.ChienPersonnel
	Profil          *models.ChienPersonnel
	Jeton           string
	Erreur          string
	NomSaisi        string
	RaceSaisie      string
	NaissanceSaisie string
}

func nouveauJetonTracker() (string, error) {
	var octets [32]byte

	if _, err := rand.Read(octets[:]); err != nil {
		return "", err
	}

	return hex.EncodeToString(octets[:]), nil
}

func (p *Pages) MonChien(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	switch r.Method {
	case http.MethodGet, http.MethodHead:
		p.afficherListeTracker(w, http.StatusOK, DonneesTracker{})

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

		nom := r.PostForm.Get("nom")
		race := r.PostForm.Get("race")
		naissance := r.PostForm.Get("date_naissance")

		chien, err := p.tracker.AjouterChien(nom, race, naissance)

		if errors.Is(err, services.ErrProfilInvalide) {
			p.afficherListeTracker(w, http.StatusBadRequest, DonneesTracker{
				Erreur:          err.Error(),
				NomSaisi:        nom,
				RaceSaisie:      race,
				NaissanceSaisie: naissance,
			})
			return
		}

		if err != nil {
			log.Printf("Tracker : %v", err)
			p.afficherErreur(w, http.StatusInternalServerError, "Impossible d'enregistrer le chien.")
			return
		}

		http.Redirect(
			w,
			r,
			"/mon-chien/profil?id="+url.QueryEscape(chien.ID),
			http.StatusSeeOther,
		)

	default:
		w.Header().Set("Allow", "GET, HEAD, POST")
		p.afficherErreur(w, http.StatusMethodNotAllowed, "Action non autorisée.")
	}
}

func (p *Pages) afficherListeTracker(w http.ResponseWriter, code int, donnees DonneesTracker) {
	chiens, err := p.tracker.Chiens()

	if err != nil {
		log.Printf("Tracker : %v", err)
		p.afficherErreur(w, http.StatusInternalServerError, "Impossible de charger les profils.")
		return
	}

	donnees.DonneesPage = DonneesPage{
		Titre:        "Mon chien",
		Page:         "tracker",
		StyleTracker: true,
	}

	donnees.Chiens = chiens
	donnees.Jeton = p.jetonTracker

	p.afficher(w, p.trackerPage, code, donnees)
}

func (p *Pages) ProfilChien(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	if !p.autoriserLecture(w, r) {
		return
	}

	id := r.URL.Query().Get("id")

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
		log.Printf("Tracker : %v", err)
		p.afficherErreur(w, http.StatusInternalServerError, "Impossible de charger le profil.")
		return
	}

	p.afficher(w, p.trackerPage, http.StatusOK, DonneesTracker{
		DonneesPage: DonneesPage{
			Titre:        chien.Nom,
			Page:         "tracker",
			StyleTracker: true,
		},
		Profil: &chien,
		Jeton:  p.jetonTracker,
	})
}
