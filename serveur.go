package main

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

type DonneePage struct {
	Meteo   Meteo
	MeteoOK bool
	Station []Station
	Erreur  string
	Min     int
	Rayon   int
	Barres       []Barre
	HauteurGraph int
}

var (
	campusLat = 48.89
	campusLon = 2.20
	urlVelib  = "https://velib-metropole-opendata.smovengo.cloud/opendata/Velib_Metropole"
	urlMeteo  = "https://api.open-meteo.com"
)
var pages = template.Must(template.ParseFiles("templates/index.html"))
var pageErr = template.Must(template.ParseFiles("templates/erreur.html"))
var pageAP = template.Must(template.ParseFiles("templates/apropos.html"))

func pageAPropos(w http.ResponseWriter, r *http.Request) {
	if err := pageAP.Execute(w, nil); err != nil {
		http.Error(w, "page indisponible", http.StatusInternalServerError)
	}
}

type DonneeErreur struct {
	Code    int
	Message string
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
	info, etat, err := recupererStations(urlVelib)
	if err != nil {
		d.Erreur = "Velib' indisponible pour le moment"
	} else {
		stations := fusionner(info, etat)
		d.Station = filtrer(stations, campusLat, campusLon, float64(rayon), minVelos)
	}
	d.Barres = construireBarres(d.Station)
	d.HauteurGraph = len(d.Barres) * 40
	fmt.Println("stations trouvees :", len(d.Station))
	if err := pages.Execute(w, d); err != nil {
		http.Error(w, "page indisponible", http.StatusInternalServerError)
	}
}

func pageStations(w http.ResponseWriter, r *http.Request) {
	info, etat, err := recupererStations(urlVelib)
	if err != nil {
		http.Error(w, "velib' indisponible", http.StatusBadGateway)
		return
	}
	stations := fusionner(info, etat)
	textMin := r.URL.Query().Get("min")
	minVelos, _ := strconv.Atoi(textMin)
	proches := filtrer(stations, campusLat, campusLon, 1000, minVelos)
	for _, s := range proches {
		fmt.Fprintf(w, "%.0f m %s : %d velos, %d places\n", s.Distance, s.Nom, s.Velos, s.Places)
	}
}

func demarrerServeur(port string) error {
	mux := http.NewServeMux()
	// chargement du css
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("GET /{$}", pageAccueil)
	mux.HandleFunc("GET /stations", pageStations)
	mux.HandleFunc("GET /apropos", pageAPropos)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		pageErreur(w, http.StatusNotFound, "Page introuvable.")
	})
	fmt.Println("Serveur sur http://" + port)
	return http.ListenAndServe(port, mux)
}
