package main

import (
	"log"
	"net/http"
	"time"

	"petcarev2/handlers"
)

func main() {
	pages, err := handlers.NouvellesPages("templates")

	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/", pages.Accueil)
	mux.HandleFunc("/chiens", pages.Chiens)
	mux.HandleFunc("/chien", pages.DetailChien)
	mux.HandleFunc("/favori", pages.GererFavori)
	mux.HandleFunc("/favoris", pages.FavorisPage)
	mux.HandleFunc("/prevention", pages.Prevention)
	mux.HandleFunc("/quiz", pages.Quiz)
	mux.HandleFunc("/a-propos", pages.APropos)

	mux.HandleFunc("/mon-chien", pages.MonChien)
	mux.HandleFunc("/mon-chien/profil", pages.ProfilChien)
	mux.HandleFunc("/mon-chien/supprimer", pages.SupprimerProfilChien)
	mux.HandleFunc("/mon-chien/poids", pages.PoidsChien)
	mux.HandleFunc("/mon-chien/carnet", pages.CarnetChien)

	mux.Handle(
		"/static/",
		http.StripPrefix("/static/", http.FileServer(http.Dir("static"))),
	)

	serveur := &http.Server{
		Addr: "127.0.0.1:8080",
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Host != "localhost:8080" && r.Host != "127.0.0.1:8080" {
				http.Error(w, "Adresse non autorisée.", http.StatusForbidden)
				return
			}

			mux.ServeHTTP(w, r)
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("PETCARE est disponible sur http://localhost:8080")
	log.Fatal(serveur.ListenAndServe())
}
