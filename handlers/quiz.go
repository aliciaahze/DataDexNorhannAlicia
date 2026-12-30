package handlers

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"time"

	"petcarev2/models"
	"petcarev2/services"
)

type ChampCacheQuiz struct {
	Nom    string
	Valeur string
}

type DonneesQuiz struct {
	DonneesPage
	Etape        int
	Total        int
	Question     models.QuestionQuiz
	Reponse      string
	ChampsCaches []ChampCacheQuiz
	Termine      bool
	Resultats    []models.ResultatQuiz
	Erreur       string
}

func (p *Pages) Quiz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	questions := services.QuestionsQuiz()
	reponses := make(models.ReponsesQuiz)

	switch r.Method {
	case http.MethodGet, http.MethodHead:
		p.afficherQuestionQuiz(w, 1, reponses, "", http.StatusOK)
		return

	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, 8192)

		if err := r.ParseForm(); err != nil {
			p.afficherErreur(w, http.StatusBadRequest, "Formulaire invalide.")
			return
		}

	default:
		w.Header().Set("Allow", "GET, HEAD, POST")
		p.afficherErreur(w, http.StatusMethodNotAllowed, "Action non autorisée.")
		return
	}

	etape, err := strconv.Atoi(r.PostForm.Get("etape"))

	if err != nil || etape < 1 || etape > len(questions) {
		p.afficherErreur(w, http.StatusBadRequest, "Étape du quiz invalide.")
		return
	}

	for _, question := range questions {
		valeur := r.PostForm.Get(question.Champ)

		for _, option := range question.Options {
			if valeur == option.Valeur {
				reponses[question.Champ] = valeur
				break
			}
		}
	}

	action := r.PostForm.Get("action")

	if action == "precedent" {

		if etape > 1 {
			etape--
		}

		p.afficherQuestionQuiz(w, etape, reponses, "", http.StatusOK)
		return
	}

	if action != "suivant" && action != "terminer" {
		p.afficherErreur(w, http.StatusBadRequest, "Action invalide.")
		return
	}

	champ := questions[etape-1].Champ

	if reponses[champ] == "" {
		p.afficherQuestionQuiz(
			w,
			etape,
			reponses,
			"Veuillez sélectionner une réponse.",
			http.StatusBadRequest,
		)
		return
	}

	if action == "suivant" && etape < len(questions) {
		p.afficherQuestionQuiz(w, etape+1, reponses, "", http.StatusOK)
		return
	}

	if action != "terminer" || etape != len(questions) {
		p.afficherErreur(w, http.StatusBadRequest, "Étape invalide.")
		return
	}

	if !services.ReponsesQuizValides(reponses) {

		for i, question := range questions {

			if reponses[question.Champ] == "" {
				p.afficherQuestionQuiz(
					w,
					i+1,
					reponses,
					"Veuillez répondre à toutes les questions.",
					http.StatusBadRequest,
				)
				return
			}
		}

		p.afficherErreur(w, http.StatusBadRequest, "Réponses invalides.")
		return
	}

	ctx, annuler := context.WithTimeout(r.Context(), 15*time.Second)
	defer annuler()

	races, err := p.api.Races(ctx)

	if err != nil {
		log.Printf("Quiz - Dog API : %v", err)

		p.afficherQuestionQuiz(
			w,
			etape,
			reponses,
			"Le catalogue est momentanément indisponible. Réessayez plus tard.",
			http.StatusServiceUnavailable,
		)
		return
	}

	resultats := services.RecommanderRaces(races, reponses)

	p.afficher(w, p.quizPage, http.StatusOK, DonneesQuiz{
		DonneesPage: DonneesPage{
			Titre:     "Vos recommandations",
			Page:      "quiz",
			StyleQuiz: true,
		},
		Termine:   true,
		Resultats: resultats,
	})
}

func (p *Pages) afficherQuestionQuiz(
	w http.ResponseWriter,
	etape int,
	reponses models.ReponsesQuiz,
	message string,
	code int,
) {
	questions := services.QuestionsQuiz()
	question := questions[etape-1]

	var champsCaches []ChampCacheQuiz

	for _, autreQuestion := range questions {

		if autreQuestion.Champ == question.Champ {
			continue
		}

		valeur := reponses[autreQuestion.Champ]

		if valeur == "" {
			continue
		}

		champsCaches = append(champsCaches, ChampCacheQuiz{
			Nom:    autreQuestion.Champ,
			Valeur: valeur,
		})
	}

	p.afficher(w, p.quizPage, code, DonneesQuiz{
		DonneesPage: DonneesPage{
			Titre:     "Quel chien est fait pour vous ?",
			Page:      "quiz",
			StyleQuiz: true,
		},
		Etape:        etape,
		Total:        len(questions),
		Question:     question,
		Reponse:      reponses[question.Champ],
		ChampsCaches: champsCaches,
		Erreur:       message,
	})
}
