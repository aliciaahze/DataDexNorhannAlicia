package services

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"petcarev2/models"
)

var ErrCarnetInvalide = errors.New("les informations saisies sont invalides")
var ErrEntreeCarnetIntrouvable = errors.New("entrée du carnet introuvable")

func dateCarnetValide(date string) bool {
	_, err := time.Parse("2006-01-02", date)
	return err == nil
}

func texteCarnetValide(texte string, maximum int) bool {
	return texte != "" && utf8.RuneCountInString(texte) <= maximum
}

func (t *Tracker) AjouterVaccination(id string, vaccin models.Vaccination) error {
	vaccin.Nom = strings.TrimSpace(vaccin.Nom)
	vaccin.DateVaccination = strings.TrimSpace(vaccin.DateVaccination)
	vaccin.DateRappel = strings.TrimSpace(vaccin.DateRappel)
	vaccin.Notes = strings.TrimSpace(vaccin.Notes)

	if !texteCarnetValide(vaccin.Nom, 120) ||
		!dateCarnetValide(vaccin.DateVaccination) ||
		utf8.RuneCountInString(vaccin.Notes) > 1000 {
		return ErrCarnetInvalide
	}

	if vaccin.DateVaccination > time.Now().Format("2006-01-02") {
		return ErrCarnetInvalide
	}

	if vaccin.DateRappel != "" {
		if !dateCarnetValide(vaccin.DateRappel) ||
			vaccin.DateRappel < vaccin.DateVaccination {
			return ErrCarnetInvalide
		}
	}

	idVaccin, err := genererIDTracker()

	if err != nil {
		return err
	}

	vaccin.ID = idVaccin

	return t.modifierChien(id, func(chien *models.ChienPersonnel) error {
		if chien.DateNaissance != "" &&
			vaccin.DateVaccination < chien.DateNaissance {
			return ErrCarnetInvalide
		}

		chien.Vaccinations = append(chien.Vaccinations, vaccin)
		return nil
	})
}

func (t *Tracker) AjouterTraitement(id string, traitement models.Traitement) error {
	traitement.Nom = strings.TrimSpace(traitement.Nom)
	traitement.DateDebut = strings.TrimSpace(traitement.DateDebut)
	traitement.DateFin = strings.TrimSpace(traitement.DateFin)
	traitement.Notes = strings.TrimSpace(traitement.Notes)

	if !texteCarnetValide(traitement.Nom, 120) ||
		!dateCarnetValide(traitement.DateDebut) ||
		utf8.RuneCountInString(traitement.Notes) > 1000 {
		return ErrCarnetInvalide
	}

	if traitement.DateFin != "" {
		if !dateCarnetValide(traitement.DateFin) ||
			traitement.DateFin < traitement.DateDebut {
			return ErrCarnetInvalide
		}
	}

	idTraitement, err := genererIDTracker()

	if err != nil {
		return err
	}

	traitement.ID = idTraitement

	return t.modifierChien(id, func(chien *models.ChienPersonnel) error {
		if chien.DateNaissance != "" &&
			traitement.DateDebut < chien.DateNaissance {
			return ErrCarnetInvalide
		}

		chien.Traitements = append(chien.Traitements, traitement)
		return nil
	})
}

func (t *Tracker) AjouterRendezVous(id string, rendezVous models.RendezVous) error {
	rendezVous.Motif = strings.TrimSpace(rendezVous.Motif)
	rendezVous.Date = strings.TrimSpace(rendezVous.Date)
	rendezVous.Heure = strings.TrimSpace(rendezVous.Heure)
	rendezVous.Veterinaire = strings.TrimSpace(rendezVous.Veterinaire)
	rendezVous.Notes = strings.TrimSpace(rendezVous.Notes)

	if !texteCarnetValide(rendezVous.Motif, 120) ||
		!dateCarnetValide(rendezVous.Date) ||
		utf8.RuneCountInString(rendezVous.Veterinaire) > 120 ||
		utf8.RuneCountInString(rendezVous.Notes) > 1000 {
		return ErrCarnetInvalide
	}

	if rendezVous.Heure != "" {
		if _, err := time.Parse("15:04", rendezVous.Heure); err != nil {
			return ErrCarnetInvalide
		}
	}

	idRendezVous, err := genererIDTracker()

	if err != nil {
		return err
	}

	rendezVous.ID = idRendezVous

	return t.modifierChien(id, func(chien *models.ChienPersonnel) error {
		chien.RendezVous = append(chien.RendezVous, rendezVous)
		return nil
	})
}

func (t *Tracker) SupprimerEntreeCarnet(idChien, idEntree, categorie string) error {
	return t.modifierChien(idChien, func(chien *models.ChienPersonnel) error {

		switch categorie {
		case "vaccinations":
			for i, vaccin := range chien.Vaccinations {
				if vaccin.ID == idEntree {
					chien.Vaccinations = append(
						chien.Vaccinations[:i],
						chien.Vaccinations[i+1:]...,
					)
					return nil
				}
			}

		case "traitements":
			for i, traitement := range chien.Traitements {
				if traitement.ID == idEntree {
					chien.Traitements = append(
						chien.Traitements[:i],
						chien.Traitements[i+1:]...,
					)
					return nil
				}
			}

		case "rendez-vous":
			for i, rendezVous := range chien.RendezVous {
				if rendezVous.ID == idEntree {
					chien.RendezVous = append(
						chien.RendezVous[:i],
						chien.RendezVous[i+1:]...,
					)
					return nil
				}
			}

		default:
			return ErrCarnetInvalide
		}

		return ErrEntreeCarnetIntrouvable
	})
}
