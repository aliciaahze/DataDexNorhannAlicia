package handlers

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"petcarev2/models"
)

type SourcePrevention interface {
	Fiches(context.Context) ([]models.FichePrevention, error)
}

type CriteresPrevention struct {
	Recherche string
	Categorie string
	Verdict   string
	Page      int
	ParPage   int
}

type PaginationPrevention struct {
	Total     int
	Page      int
	Pages     int
	Precedent string
	Suivant   string
}

type DonneesPrevention struct {
	DonneesPage
	Fiches     []models.FichePrevention
	Criteres   CriteresPrevention
	Pagination PaginationPrevention
}

func lireCriteresPrevention(valeurs url.Values) CriteresPrevention {
	page, _ := strconv.Atoi(valeurs.Get("page"))

	if page < 1 {
		page = 1
	}

	parPage, _ := strconv.Atoi(valeurs.Get("par_page"))

	if parPage != 12 && parPage != 24 && parPage != 48 {
		parPage = 12
	}

	categorie := valeurs.Get("categorie")

	switch categorie {
	case "food", "plant", "medication", "household":
	default:
		categorie = ""
	}

	verdict := valeurs.Get("verdict")

	switch verdict {
	case "danger", "caution", "safe":
	default:
		verdict = ""
	}

	return CriteresPrevention{
		Recherche: strings.TrimSpace(valeurs.Get("q")),
		Categorie: categorie,
		Verdict:   verdict,
		Page:      page,
		ParPage:   parPage,
	}
}

func filtrerPrevention(fiches []models.FichePrevention, criteres CriteresPrevention) []models.FichePrevention {
	resultats := make([]models.FichePrevention, 0)
	recherche := normaliser(criteres.Recherche)

	for _, fiche := range fiches {
		texte := normaliser(
			fiche.Nom + " " +
				fiche.Description + " " +
				strings.Join(fiche.NomsOriginaux, " "),
		)

		if recherche != "" && !strings.Contains(texte, recherche) {
			continue
		}

		if criteres.Categorie != "" && fiche.Categorie != criteres.Categorie {
			continue
		}

		if criteres.Verdict != "" && fiche.Verdict != criteres.Verdict {
			continue
		}

		resultats = append(resultats, fiche)
	}

	return resultats
}

func (c CriteresPrevention) lien(page int) string {
	valeurs := url.Values{}

	valeurs.Set("q", c.Recherche)
	valeurs.Set("categorie", c.Categorie)
	valeurs.Set("verdict", c.Verdict)
	valeurs.Set("page", strconv.Itoa(page))
	valeurs.Set("par_page", strconv.Itoa(c.ParPage))

	return "/prevention?" + valeurs.Encode()
}

func paginerPrevention(fiches []models.FichePrevention, criteres CriteresPrevention) ([]models.FichePrevention, PaginationPrevention) {
	total := len(fiches)
	pages := (total + criteres.ParPage - 1) / criteres.ParPage

	if pages < 1 {
		pages = 1
	}

	page := criteres.Page

	if page > pages {
		page = pages
	}

	debut := (page - 1) * criteres.ParPage
	fin := debut + criteres.ParPage

	if fin > total {
		fin = total
	}

	pagination := PaginationPrevention{
		Total: total,
		Page:  page,
		Pages: pages,
	}

	if page > 1 {
		pagination.Precedent = criteres.lien(page - 1)
	}

	if page < pages {
		pagination.Suivant = criteres.lien(page + 1)
	}

	return fiches[debut:fin], pagination
}

func (p *Pages) Prevention(w http.ResponseWriter, r *http.Request) {
	if !p.autoriserLecture(w, r) {
		return
	}

	ctx, annuler := context.WithTimeout(r.Context(), 15*time.Second)
	defer annuler()

	fiches, err := p.preventionAPI.Fiches(ctx)

	if err != nil {
		log.Printf("Erreur BioVet : %v", err)

		p.afficherErreur(
			w,
			http.StatusServiceUnavailable,
			"Les informations de prévention sont momentanément indisponibles.",
		)

		return
	}

	criteres := lireCriteresPrevention(r.URL.Query())

	fiches = filtrerPrevention(fiches, criteres)
	fiches, pagination := paginerPrevention(fiches, criteres)

	donnees := DonneesPrevention{
		DonneesPage: DonneesPage{
			Titre:           "Les bons gestes",
			Page:            "prevention",
			StylePrevention: true,
		},
		Fiches:     fiches,
		Criteres:   criteres,
		Pagination: pagination,
	}

	p.afficher(w, p.prevention, http.StatusOK, donnees)
}
