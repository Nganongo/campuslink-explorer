# CampusLink Explorer · Vélib' et météo autour du campus

> Mission FR05 · Ynov Nanterre B1 · Dév. Web & Conso. d'API
> Site web en Go (bibliothèque standard uniquement), HTML et CSS, sans JavaScript.

## 1. L'univers et les fonctions

**Univers :** la mobilité autour du campus. Le site aide les étudiants à savoir s'ils peuvent rentrer ou partir en Vélib' : il montre la météo actuelle du campus et les stations Vélib' proches, avec le nombre de vélos (dont électriques) et de places libres, en temps réel.

**Public visé :** les étudiants et le personnel du campus Ynov Nanterre.

**Fonctions réalisées (socle) :**

| Réf. | Fonction | Où |
|---|---|---|
| S1 | Accueil (météo + 3 stations les plus proches), catalogue, page d'erreur, en-tête et pied communs | `/`, `/stations`, `erreur.html` |
| S1 | Page « À propos » (équipe et journal de bord) | `/apropos` |
| S1 | Fiche d'une station (disponibilité, jauge, capacité, position et lien vers la carte) | `/stations/{id}` |
| S2 | Quatre routes d'API décodées dans des structs Go : Open-Meteo `forecast`, Vélib' `station_information` et `station_status`, API Géo `communes` | `meteo.go`, `velib.go`, `commune.go` |
| S3 | Recherche dans **le nom** et **le code** de la station, sans tenir compte des majuscules | `catalogue.go` → `rechercher` |
| S4 | Deux filtres numériques combinables : **distance maximale** du campus et **nombre minimum de vélos** ; le formulaire garde les valeurs | `filtre.go` → `filtrer` |
| S5 | Deux tris (**distance**, **vélos disponibles**), 10/20/30 par page, liens précédent/suivant qui gardent recherche, filtres et tri | `catalogue.go` → `trier`, `paginer` |
| S6 | Délai maximal sur chaque appel, 400 si paramètre invalide, 404 si adresse inconnue, 502 si Vélib' ne répond pas, bandeau d'erreur sur l'accueil | `api.go`, `serveur.go` |
| S7 | Graphique SVG en barres calculé par le serveur : vélos disponibles des stations affichées (longueur proportionnelle à la station la mieux remplie) | `graphique.go` → `construireBarres`, `index.html` |
| S8 | `html/template` uniquement, entrées validées (`lireEntier`), aucune clé (API sans clé), aucune donnée collectée sur les visiteurs | |

**Niveau + :** trois API combinées sur l'accueil (Open-Meteo, Vélib', API Géo) ; cache des stations pendant 2 minutes (`velib.go` → `recupererStationsCache`), pour ne pas rappeler Vélib' à chaque page.

## 2. Lancer le site

**Prérequis :** Go 1.22 ou plus récent (`go version`), Git, une connexion Internet.

```bash
git clone https://github.com/Nganongo/campuslink-explorer.git
cd campuslink-explorer
go run .
```

Puis ouvrir **http://localhost:8080** dans le navigateur. Arrêter le serveur avec `Ctrl+C`.

## 3. Les routes du site

| Méthode et route | Paramètres | Rôle |
|---|---|---|
| `GET /` | `min`, `rayon` (facultatifs) | Accueil : météo du campus, stations à moins de 1 km et graphique |
| `GET /stations` | `q` (texte), `rayon` (500, 1000, 2000, 5000 m ; défaut 5000), `min` (≥ 0 ; défaut 0), `tri` (`distance` ou `velos`), `page` (≥ 1), `parpage` (10, 20 ou 30) | Catalogue avec recherche, filtres, tri et pagination |
| `GET /stations/{id}` | `id` : identifiant Vélib' | Fiche d'une station (404 si inconnue, 400 si l'id n'est pas un nombre) |
| `GET /apropos` | aucun | L'équipe et le journal de bord |
| `GET /static/…` | | Fichiers CSS |
| toute autre adresse | | Page d'erreur 404 |

Exemple : `/stations?q=nanterre&rayon=2000&min=5&tri=velos&parpage=10&page=2`

## 4. Les API utilisées

| API | Route exploitée | Ce qu'elle apporte |
|---|---|---|
| Open-Meteo | `GET https://api.open-meteo.com/v1/forecast?latitude=…&longitude=…&current=temperature_2m,wind_speed_10m&timezone=Europe/Paris` | Température et vent actuels au campus |
| Vélib' Métropole (GBFS) | `GET …/Velib_Metropole/station_information.json` | La collection : ~1 500 stations (nom, code, position, capacité) |
| Vélib' Métropole (GBFS) | `GET …/Velib_Metropole/station_status.json` | L'état en temps réel : vélos mécaniques et électriques, places libres |
| API Géo (geo.api.gouv.fr) | `GET https://geo.api.gouv.fr/communes?lat=…&lon=…&fields=nom,code,codesPostaux,population` | La commune du campus (nom, code postal, population), affichée dans le pied de page |

Adresse de base Vélib' : `https://velib-metropole-opendata.smovengo.cloud/opendata/Velib_Metropole`
Les deux routes Vélib' sont jointes en Go par `station_id` (une `map`). La recherche, les filtres, le tri et la pagination sont programmés en Go : on n'utilise aucun paramètre de filtrage des API.

**Sources des données :** Vélib' Métropole (open data, licence ODbL), Open-Meteo (CC BY 4.0) et API Géo (Etalab, licence ouverte). Elles sont citées dans le pied de page.

## 5. Scénario de test

| # | Requête | Situation | Résultat attendu | Résultat obtenu |
|---|---|---|---|---|
| 1 | `/` | Cas normal | Météo du campus + 3 stations les plus proches avec jauge | ✅ 11.7 °C, Chanzy 341 m, Hôtel de Ville 484 m, Gare 638 m |
| 2 | `/stations` | Sans paramètre | Stations à moins de 5 km, triées par distance, 10 par page | ✅ 61 stations, page 1 |
| 3 | `/stations?q=nanterre` | Recherche par nom | Seules les stations dont le nom contient « nanterre » | |
| 4 | `/stations?q=NANTERRE` | Majuscules | Mêmes résultats que le test 3 | |
| 5 | `/stations?q=92003` | Recherche par code | La station Chanzy - Sud-Est | |
| 6 | `/stations?q=zzzz` | Aucun résultat | Message « Aucune station ne correspond » | |
| 7 | `/stations?rayon=2000&min=10&tri=velos` | Deux filtres + tri | Stations à moins de 2 km avec au moins 10 vélos, la plus remplie d'abord ; le formulaire garde 2 km, 10, « Vélos » | |
| 8 | Clic sur « Suivant » depuis le test 7 | Pagination | Page 2 avec les mêmes filtres dans l'adresse | |
| 9 | `/stations?parpage=20` | Taille de page | 20 stations par page | |
| 10 | `/stations?min=abc` | Paramètre invalide | Page d'erreur 400 | ✅ Erreur 400 « Paramètre invalide » |
| 11 | `/stations?parpage=15` | Valeur interdite | Page d'erreur 400 | |
| 12 | `/nimporte` | Adresse inconnue | Page d'erreur 404 | ✅ Erreur 404 « Page introuvable » |
| 13 | `/stations/1` | Station inconnue | Page d'erreur 404 | |
| 14 | `/stations` Wi-Fi coupé | API en panne | Page d'erreur 502, le serveur continue de tourner | ✅ Erreur 502 « Vélib' ne répond pas » |
| 15 | `/` Wi-Fi coupé | API en panne | Bandeau « Données indisponibles », pas de page cassée | ✅ bandeau affiché |
| 16 | `/apropos` | Page À propos | L'équipe et le journal de bord, même menu que les autres pages | |

## 6. L'équipe et l'usage de l'IA

**Qui a fait quoi**

| Membre | Réalisations |
|---|---|
| NGANONGO | `api.go` (appel générique avec délai), `meteo.go`, `velib.go`, `filtre.go` (jointure, distance, filtres, jauge, vélos électriques), `catalogue.go` (recherche, tri, pagination), `serveur.go` (routes, accueil, catalogue, fiche station, erreurs 400/502), cache des stations, `commune.go` (API Géo) |
| Antonin Mingot | Page d'erreur (`erreur.html`, `pageErreur`) et route 404 pour les adresses inconnues, page À propos (`apropos.html`, `pageAPropos`), graphique SVG (`graphique.go`), `.gitignore` |

**Usage de l'IA (Claude)**

- **Ce qui a été demandé :** le choix des API, une proposition d'architecture (un fichier par rôle), des explications pas à pas sur Go (`net/http`, `encoding/json`, `html/template`, `sort.Slice`, `url.Values`), la relecture et la correction de nos erreurs, un gabarit HTML/CSS de départ, des squelettes de fonctions à compléter, la rédaction de ce README.
- **Ce qui a été vérifié par nous :** chaque fonction a été testée dans le terminal avant d'être branchée (nombre de stations, distances, tri, pagination) ; les pages ont été testées dans le navigateur avec les cas du scénario ci-dessus ; les URL des API ont été testées à la main dans le navigateur.
