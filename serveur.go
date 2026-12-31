package main

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

type DonneePage struct {
	Meteo        Meteo
	MeteoOK      bool
	Station      []Station
	Erreur       string
	Min          int
	Rayon        int
	Barres       []Barre
	HauteurGraph int
	Service      string
}

var (
	campusLat = 48.89
	campusLon = 2.20
	urlVelib  = "https://velib-metropole-opendata.smovengo.cloud/opendata/Velib_Metropole"
	urlMeteo  = "https://api.open-meteo.com"
)

var (
	pages           = template.Must(template.ParseFiles("templates/index.html"))
	modeleCatalogue = template.Must(template.ParseFiles("templates/catalogue.html"))
)

var (
	pageErr = template.Must(template.ParseFiles("templates/erreur.html"))
	pageAP  = template.Must(template.ParseFiles("templates/apropos.html"))
)

func pageAPropos(w http.ResponseWriter, r *http.Request) {
	if err := pageAP.Execute(w, nil); err != nil {
		http.Error(w, "page indisponible", http.StatusInternalServerError)
	}
}

type DonneeErreur struct {
	Code    int
	Message string
}

var modeleStation = template.Must(template.ParseFiles("templates/station.html"))

func pageStation(w http.ResponseWriter, r *http.Request) {
	// l'id vient de l'adresse : /stations/{id}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		pageErreur(w, http.StatusBadRequest, "Identifiant de station invalide.")
		return
	}
	infos, etats, err := recupererStationsCache(urlVelib)
	if err != nil {
		pageErreur(w, http.StatusBadGateway, "Vélib' ne répond pas pour le moment.")
		return
	}
	// on cherche la station qui a cet id
	for _, s := range fusionner(infos, etats) {
		if s.ID == id {
			s.Distance = distance(campusLat, campusLon, s.Latitude, s.Longitude)
			modeleStation.Execute(w, s)
			return // trouvée : on s'arrête là
		}
	}
	// la boucle est finie sans trouver → 404
	pageErreur(w, http.StatusNotFound, "Station introuvable.")
}

func pageErreur(w http.ResponseWriter, code int, message string) {
	var tampon bytes.Buffer
	if err := pageErr.Execute(&tampon, DonneeErreur{Code: code, Message: message}); err != nil {
		http.Error(w, message, code)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	w.Write(tampon.Bytes())
}

func pageAccueil(w http.ResponseWriter, r *http.Request) {
	var d DonneePage
	m, err := recupererMeteo(urlMeteo, campusLat, campusLon)
	if err != nil {
		d.Erreur = "Meteo indisponible pour le moment"
	} else {
		d.Meteo = m
		d.MeteoOK = true
	}
	minVelos := 0
	textMin := r.URL.Query().Get("min")
	if textMin != "" {
		n, err := strconv.Atoi(textMin)
		if err != nil || n < 0 {
			http.Error(w, "parametre min invalide", http.StatusBadRequest)
			return
		}
		minVelos = n
	}
	rayon := 1000
	textRayon := r.URL.Query().Get("rayon")
	if textRayon != "" {
		n, err := strconv.Atoi(textRayon)
		if err != nil || n <= 0 {
			http.Error(w, "parametre rayon invalide", http.StatusBadRequest)
			return
		}
		rayon = n
	}
	d.Min = minVelos
	d.Rayon = rayon
	// stations Velib : on telecharge les deux listes, on les fusionne,
	// puis on garde celles a moins de 1000 m du campus
	info, etat, err := recupererStationsCache(urlVelib)
	if err != nil {
		d.Erreur = "Velib' indisponible pour le moment"
	} else {
		stations := fusionner(info, etat)
		d.Station = filtrer(stations, campusLat, campusLon, float64(rayon), minVelos)
	}
	if c, err := recupererCommune(campusLat, campusLon); err == nil {
		d.Service = fmt.Sprintf("%s (%d habitants)", c.Nom, c.Population)
	}
	d.Barres = construireBarres(d.Station)
	d.HauteurGraph = len(d.Barres) * 40
	if err := pages.Execute(w, d); err != nil {
		fmt.Println("erreur template :", err)
	}
}

func pageCatalogue(w http.ResponseWriter, r *http.Request) {
	// 1. lire les paramètres de l'URL
	d := DonneeCatalogue{
		Q:          r.URL.Query().Get("q"),
		Tri:        r.URL.Query().Get("tri"),
		Electrique: r.URL.Query().Get("electrique") == "1",
	}

	var err1, err2, err3, err4 error
	d.Rayon, err1 = lireEntier(r, "rayon", 5000)
	d.Min, err2 = lireEntier(r, "min", 0)   // ← 0 vélo minimum : on ne cache rien
	d.Page, err3 = lireEntier(r, "page", 1) // ← sans précision, on montre la page 1
	d.ParPage, err4 = lireEntier(r, "parpage", 10)

	// 2. paramètre invalide → 400
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil ||
		d.Rayon <= 0 || d.Min < 0 || d.Page < 1 ||
		(d.ParPage != 10 && d.ParPage != 20 && d.ParPage != 30) {
		pageErreur(w, http.StatusBadRequest, "Paramètre invalide.")
		return
	}
	if d.Tri != "velos" {
		d.Tri = "distance"
	}

	// 3. appeler l'API ; en panne → 502
	infos, etats, err := recupererStationsCache(urlVelib)
	if err != nil {
		pageErreur(w, http.StatusBadGateway, "Vélib' ne répond pas pour le moment.")
		return
	}

	// 4. filtrer → rechercher → trier → découper en pages
	stations := filtrer(fusionner(infos, etats), campusLat, campusLon, float64(d.Rayon), d.Min)
	stations = filtrerElectrique(stations, d.Electrique)
	stations = rechercher(stations, d.Q)
	trier(stations, d.Tri)
	d.Total = len(stations)
	d.Stations = paginer(stations, d.Page, d.ParPage)

	// 5. liens précédent / suivant (0 = pas de lien)
	if d.Page > 1 {
		d.PagePrec = d.Page - 1
	}
	if d.Page*d.ParPage < d.Total { // ← il reste des stations après cette page
		d.PageSuiv = d.Page + 1
	}

	modeleCatalogue.Execute(w, d)
}

// lit un paramètre entier ; s'il est absent → valeur par défaut ; s'il est faux → erreur
func lireEntier(r *http.Request, nom string, defaut int) (int, error) {
	texte := r.URL.Query().Get(nom)
	if texte == "" {
		return defaut, nil
	}
	return strconv.Atoi(texte)
}

func demarrerServeur(port string) error {
	mux := http.NewServeMux()
	// chargement du css
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("GET /{$}", pageAccueil)
	mux.HandleFunc("GET /stations/{id}", pageStation)
	mux.HandleFunc("GET /stations", pageCatalogue)
	mux.HandleFunc("GET /apropos", pageAPropos)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		pageErreur(w, http.StatusNotFound, "Page introuvable.")
	})
	fmt.Println("Serveur sur http://" + port)
	return http.ListenAndServe(port, mux)
}
