package models

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"petcarev2/data/traductions"
)

type ElementBioVet struct {
	ID        string `json:"id"`
	Categorie string `json:"category"`

	Noms struct {
		Anglais []string `json:"en"`
	} `json:"names"`

	Verdicts struct {
		Chien string `json:"dog"`
	} `json:"verdicts"`

	Notes struct {
		Anglais string `json:"en"`
	} `json:"notes"`

	Sources  []string `json:"sources"`
	Evidence string   `json:"evidence"`
}

type ReponseBioVet struct {
	Meta struct {
		Version     string `json:"version"`
		Licence     string `json:"license"`
		Attribution string `json:"attribution"`
		Date        string `json:"updated"`
	} `json:"meta"`

	Items []ElementBioVet `json:"items"`
}

type FichePrevention struct {
	ID            string
	Nom           string
	Description   string
	Categorie     string
	Verdict       string
	Evidence      string
	NomsOriginaux []string
	Sources       []string
}

func (e ElementBioVet) Empreinte() string {
	texte := strings.Join([]string{
		e.Categorie,
		e.Verdicts.Chien,
		e.Evidence,
		strings.Join(e.Noms.Anglais, "\x1f"),
		e.Notes.Anglais,
		strings.Join(e.Sources, "\x1f"),
	}, "\n")

	return fmt.Sprintf("%x", sha256.Sum256([]byte(texte)))
}

func (e ElementBioVet) FicheFrancaise() (FichePrevention, bool) {
	if e.Evidence != "consensus" && e.Evidence != "clinic-reviewed" {
		return FichePrevention{}, false
	}

	switch e.Verdicts.Chien {
	case "danger", "caution", "safe":
	default:
		return FichePrevention{}, false
	}

	traduction, existe := traductions.ChercherPrevention(
		e.ID,
		e.Empreinte(),
	)

	if !existe || len(e.Sources) == 0 {
		return FichePrevention{}, false
	}

	return FichePrevention{
		ID:            e.ID,
		Nom:           traduction.Nom,
		Description:   traduction.Description,
		Categorie:     e.Categorie,
		Verdict:       e.Verdicts.Chien,
		Evidence:      e.Evidence,
		NomsOriginaux: e.Noms.Anglais,
		Sources:       e.Sources,
	}, true
}

func (f FichePrevention) CategorieFrancaise() string {
	switch f.Categorie {
	case "food":
		return "Alimentation"
	case "plant":
		return "Plantes"
	case "medication":
		return "Médicaments"
	case "household":
		return "Dangers domestiques"
	default:
		return "Autres"
	}
}

func (f FichePrevention) VerdictFrancais() string {
	switch f.Verdict {
	case "danger":
		return "À éviter / dangereux"
	case "caution":
		return "Précautions nécessaires"
	case "safe":
		return "Généralement autorisé"
	default:
		return "Non évalué"
	}
}
