package handlers

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"petcarev2/models"
	"petcarev2/services"
)

type DonneesTracker struct {
	DonneesPage
	Chiens                   []models.ChienPersonnel
	Profil                   *models.ChienPersonnel
	Races                    []string
	SuggestionsIndisponibles bool
	Jeton                    string
	Erreur                   string
	NomSaisi                 string
	RaceSaisie               string
	NaissanceSaisie          string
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
		p.afficherListeTracker(w, r, http.StatusOK, DonneesTracker{})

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
			p.afficherListeTracker(w, r, http.StatusBadRequest, DonneesTracker{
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

func (p *Pages) afficherListeTracker(w http.ResponseWriter, r *http.Request, code int, donnees DonneesTracker) {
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

	donnees.Races, donnees.SuggestionsIndisponibles = p.recupererRacesTracker(r.Context())

	p.afficher(w, p.trackerPage, code, donnees)
}

func (p *Pages) recupererRacesTracker(ctx context.Context) ([]string, bool) {
	ctx, annuler := context.WithTimeout(ctx, 5*time.Second)
	defer annuler()

	if p.api == nil {
		return nil, true
	}

	races, err := p.api.Races(ctx)

	if err != nil {
		log.Printf("Tracker - catalogue des races : %v", err)
		return nil, true
	}

	noms := make([]string, 0, len(races))
	dejaAjoutes := make(map[string]bool)

	for _, race := range races {
		nom := strings.TrimSpace(race.NomFrancais())
		cle := strings.ToLower(nom)

		if nom != "" && !dejaAjoutes[cle] {
			noms = append(noms, nom)
			dejaAjoutes[cle] = true
		}
	}

	sort.Slice(noms, func(i, j int) bool {
		return normaliser(noms[i]) < normaliser(noms[j])
	})

	return noms, len(noms) == 0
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

func (p *Pages) SupprimerProfilChien(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		p.afficherErreur(w, http.StatusMethodNotAllowed, "Action non autorisée.")
		return
	}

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

	if r.PostForm.Get("confirmation") != "oui" {
		p.afficherErreur(w, http.StatusBadRequest, "Vous devez confirmer la suppression.")
		return
	}

	id := r.PostForm.Get("id")

	if id == "" {
		p.afficherErreur(w, http.StatusBadRequest, "Aucun chien sélectionné.")
		return
	}

	err := p.tracker.SupprimerChien(id)

	if errors.Is(err, services.ErrChienIntrouvable) {
		p.afficherErreur(w, http.StatusNotFound, "Ce profil n'existe pas.")
		return
	}

	if err != nil {
		log.Printf("Tracker - suppression : %v", err)
		p.afficherErreur(w, http.StatusInternalServerError, "Impossible de supprimer le profil.")
		return
	}

	http.Redirect(w, r, "/mon-chien", http.StatusSeeOther)
}
