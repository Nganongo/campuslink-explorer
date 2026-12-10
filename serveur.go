package main

import (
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
}

var (
	campusLat = 48.89
	campusLon = 2.20
	urlVelib  = "https://velib-metropole-opendata.smovengo.cloud/opendata/Velib_Metropole"
	urlMeteo  = "https://api.open-meteo.com"
)
var pages = template.Must(template.ParseFiles("templates/index.html"))

func pageAccueil(w http.ResponseWriter, r *http.Request) {
	var d DonneePage
	m, err := recupererMeteo(urlMeteo, campusLat, campusLon)
	if err != nil {
		d.Erreur = "Meteo indisponible pour le moment"
	} else {
		d.Meteo = m
		d.MeteoOK = true
	}
	minVelos, _ := strconv.Atoi(r.URL.Query().Get("min"))
	rayon, err := strconv.Atoi(r.URL.Query().Get("rayon"))
	if err != nil {
		rayon = 1000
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
	fmt.Println("Serveur sur http://" + port)
	return http.ListenAndServe(port, mux)
}