package services

import "petcarev2/models"

func QuestionsQuiz() []models.QuestionQuiz {
	return []models.QuestionQuiz{
		{
			Champ:       "logement",
			Titre:       "Dans quel type de logement vivez-vous ?",
			Description: "Votre environnement est un premier élément à prendre en compte.",
			Options: []models.OptionQuiz{
				{Valeur: "appartement", Label: "Un appartement"},
				{Valeur: "maison", Label: "Une maison"},
			},
		},
		{
			Champ:       "rythme",
			Titre:       "Comment décririez-vous votre rythme de vie ?",
			Description: "Pensez à votre quotidien habituel et à vos activités.",
			Options: []models.OptionQuiz{
				{Valeur: "calme", Label: "Plutôt calme"},
				{Valeur: "modere", Label: "Modérément actif"},
				{Valeur: "actif", Label: "Très actif et sportif"},
			},
		},
		{
			Champ:       "famille",
			Titre:       "Votre futur compagnon vivra-t-il avec des enfants ?",
			Description: "La cohabitation dépend aussi du tempérament et de l'histoire de chaque chien.",
			Options: []models.OptionQuiz{
				{Valeur: "oui", Label: "Oui"},
				{Valeur: "non", Label: "Non"},
			},
		},
		{
			Champ:       "autres_chiens",
			Titre:       "Possédez-vous déjà un chien ?",
			Description: "Cette information aide à réfléchir à la future cohabitation.",
			Options: []models.OptionQuiz{
				{Valeur: "oui", Label: "Oui"},
				{Valeur: "non", Label: "Non"},
			},
		},
		{
			Champ:       "entretien",
			Titre:       "Quel niveau d'entretien êtes-vous prêt à assurer ?",
			Description: "Certaines races demandent davantage de brossage et de toilettage.",
			Options: []models.OptionQuiz{
				{Valeur: "simple", Label: "Je préfère un entretien simple"},
				{Valeur: "indifferent", Label: "Un entretien régulier ne me dérange pas"},
			},
		},
		{
			Champ:       "poils",
			Titre:       "La perte de poils est-elle un critère important ?",
			Description: "Les races peuvent avoir des niveaux de perte de poils différents.",
			Options: []models.OptionQuiz{
				{Valeur: "faible", Label: "Je préfère un chien qui perd peu de poils"},
				{Valeur: "indifferent", Label: "Cela ne me dérange pas"},
			},
		},
		{
			Champ:       "experience",
			Titre:       "Avez-vous déjà eu un chien auparavant ?",
			Description: "Votre expérience peut vous aider à anticiper ses besoins d'éducation.",
			Options: []models.OptionQuiz{
				{Valeur: "debutant", Label: "Non, ce sera mon premier chien"},
				{Valeur: "experimente", Label: "Oui, j'ai déjà vécu avec un chien"},
			},
		},
		{
			Champ:       "taille",
			Titre:       "Quel gabarit de chien préférez-vous ?",
			Description: "Choisissez votre préférence en matière de poids adulte.",
			Options: []models.OptionQuiz{
				{Valeur: "petit", Label: "Petit, moins de 10 kg"},
				{Valeur: "moyen", Label: "Moyen, de 10 à 25 kg"},
				{Valeur: "grand", Label: "Grand, plus de 25 kg"},
				{Valeur: "indifferent", Label: "Je n'ai pas de préférence"},
			},
		},
	}
}

func ReponsesQuizValides(reponses models.ReponsesQuiz) bool {
	questions := QuestionsQuiz()

	if len(reponses) != len(questions) {
		return false
	}

	for _, question := range questions {
		reponse := reponses[question.Champ]
		valide := false

		for _, option := range question.Options {
			if reponse == option.Valeur {
				valide = true
				break
			}
		}

		if !valide {
			return false
		}
	}

	return true
}
