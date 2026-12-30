package handlers

import "net/http"

func (p *Pages) APropos(w http.ResponseWriter, r *http.Request) {
	if !p.autoriserLecture(w, r) {
		return
	}

	p.afficher(w, p.aProposPage, http.StatusOK, DonneesPage{
		Titre:        "À propos",
		Page:         "a-propos",
		StyleAPropos: true,
	})
}
