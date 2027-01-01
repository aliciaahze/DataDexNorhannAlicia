# PETCARE

## Présentation

PETCARE est un site web réalisé à Ynov dans le cadre du projet **DataDex : fetch & show**. Il aide les propriétaires et les futurs adoptants à découvrir les races de chiens, à prévenir les dangers du quotidien et à suivre leur animal.

Le site est développé en **Go** (librairie standard uniquement), **HTML** et **CSS**, sans JavaScript. La recherche, les filtres, la pagination et les favoris sont traités côté serveur en Go.

## Fonctionnalités

### Obligatoires

| Fonctionnalité | Détail |
|---|---|
| Recherche | Races : nom français, nom d'origine, pays et autres appellations |
| Filtres cumulables | Groupe de races, niveau d'énergie, adaptation en appartement |
| Pagination | 10, 20 ou 30 races par page (20 par défaut) |
| Favoris | Ajout et suppression, liste commune enregistrée dans `data/favoris.json` |

Les résultats de recherche s'affichent directement sur la page collection (`/chiens`), ce qui permet de combiner la recherche avec les filtres.

### Complémentaires

- **Les bons gestes** : fiches sur les aliments, plantes, médicaments et produits, avec recherche, filtres (catégorie, verdict) et pagination (12, 24 ou 48).
- **Santé** : prédispositions connues sur la fiche d'une race, lorsqu'elles sont disponibles.
- **Quiz** : jusqu'à trois races suggérées selon le mode de vie.
- **Mon chien** : profils, suivi du poids, vaccinations, traitements et rendez-vous vétérinaires.

## Prérequis

- Go 1.22 ou plus récent
- Git
- Une connexion Internet (données des API et photos)

Aucune clé d'API ni dépendance externe n'est nécessaire.

## Installation et lancement

```bash
git clone https://github.com/aliciaahze/DataDexNorhannAlicia.git
cd DataDexNorhannAlicia
go run .
```

Ouvrir ensuite <http://localhost:8080>.

La commande doit être lancée depuis la racine du projet, car les dossiers `templates`, `static` et `data` sont lus avec des chemins relatifs. Le port `8080` doit être libre. Le serveur n'est accessible que depuis la machine locale.

Pour lancer les tests :

```bash
go test ./...
```

## Routes

| Méthode | Route | Description |
|---|---|---|
| GET | `/` | Page d'accueil |
| GET | `/chiens` | Collection des races, recherche, filtres et pagination. Paramètres : `q`, `groupe`, `energie`, `appartement`, `page`, `par_page` |
| GET | `/chien?id=` | Détails d'une race |
| GET | `/favoris` | Liste des favoris |
| POST | `/favori` | Ajoute ou retire un favori |
| GET | `/prevention` | Fiches de prévention. Paramètres : `q`, `categorie`, `verdict`, `page`, `par_page` |
| GET, POST | `/quiz` | Questionnaire et recommandations |
| GET, POST | `/mon-chien` | Liste et création des profils |
| GET | `/mon-chien/profil?id=` | Profil d'un chien |
| POST | `/mon-chien/supprimer` | Supprime un profil, après confirmation |
| GET, POST | `/mon-chien/poids` | Suivi du poids (`?id=` en lecture) |
| GET, POST | `/mon-chien/carnet` | Carnet de suivi (`?id=&categorie=` en lecture ; catégories `vaccinations`, `traitements`, `rendez-vous`) |
| GET | `/a-propos` | Présentation du projet et FAQ |
| GET | `/static/` | Fichiers CSS |

Les routes inconnues renvoient une page d'erreur 404.

## API utilisée

### Dog API v2 (API principale)

Base : `https://dogapi.dog/api/v2` — [documentation](https://dogapi.dog/docs/api-v2)

| Endpoint | Utilisation |
|---|---|
| `GET /breeds` | Collection des races (catalogue, favoris, quiz, suggestions de races) |
| `GET /breeds/{id}` | Détails d'une race et vérification avant ajout aux favoris |
| `GET /groups` | Groupes de races, pour l'affichage et le filtre |

La pagination de l'API (`page[size]`, `page[number]`) sert uniquement à récupérer le catalogue complet. La recherche, les filtres et la pagination affichée sont ensuite faits à la main en Go.

### Sources complémentaires (JSON)

| Source | URL | Utilisation | Licence |
|---|---|---|---|
| BioVet | `https://cdn.jsdelivr.net/gh/Bio-Vet/pet-food-safety@main/data/items.json` | Fiches de prévention | CC BY 4.0 |
| Breed Health Score | `https://breedhealthscore.com/api/breeds.json` | Prédispositions de santé (cache d'une heure) | CC BY 4.0 |

Certaines traductions françaises ont été réalisées avec l'assistance d'une intelligence artificielle.

## Gestion des erreurs

- Les appels aux API ont un délai maximal.
- Si une source est indisponible, le site affiche un message ou une page d'erreur au lieu de planter.
- Les codes HTTP utilisés sont notamment 400, 403, 404, 405, 500 et 503.

## Structure du projet

```text
.
├── main.go       # serveur et routes
├── handlers/     # traitement des requêtes
├── services/     # appels aux API, favoris, quiz, suivi
├── models/       # structures de données
├── templates/    # pages HTML
├── static/css/   # feuilles de style
└── data/         # favoris, suivi et traductions
```

## Limites

- Pas de comptes utilisateurs : les favoris et les profils sont partagés par toutes les personnes utilisant la même instance.
- Certaines caractéristiques peuvent manquer dans les sources.
- Les informations sont indicatives et ne remplacent pas l'avis d'un vétérinaire.
