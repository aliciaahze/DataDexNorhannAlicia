package models

type OptionQuiz struct {
	Valeur string
	Label  string
}

type QuestionQuiz struct {
	Champ       string
	Titre       string
	Description string
	Options     []OptionQuiz
}

type ReponsesQuiz map[string]string

type ResultatQuiz struct {
	Race         Race
	Score        int
	Explications []string
}
