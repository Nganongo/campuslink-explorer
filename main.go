package main

import (
	"fmt"
	"os"
)

func main() {
	// lat := 48.89
	// lon := 2.20
	// m, err := recupererMeteo("https://api.open-meteo.com", lat, lon)
	// if err != nil {
	// 	fmt.Println("ERREUR", err)
	// 	os.Exit(1)
	// }
	// fmt.Printf("Meteo du campus à %s: %.1f °C, vent %.1f km/h\n", m.Current.Time, m.Current.Temperature, m.Current.Vent)

	// info, etat, err := recupererStations("https://velib-metropole-opendata.smovengo.cloud/opendata/Velib_Metropole")
	// if err != nil {
	// 	fmt.Println("ERREUR", err)
	// 	os.Exit(1)
	// }
	// fmt.Println(len(info), len(etat))
	// station := fusionner(info, etat)
	// fmt.Println(len(station))
	// fmt.Printf("%+v\n", station[0])
	// s := station[0]
	// d := distance(lat, lon, station[0].Latitude, station[0].Longitude)
	// fmt.Printf("%s : %.0f m\n", s.Nom, d)

	// proches := filtrer(station, lat, lon, 1000, 0)
	// fmt.Println(len(proches), "stations à moins de 1 km")
	// for _, s := range proches {
	// 	fmt.Printf("%.0f m  %s : %d vélos, %d places\n", s.Distance, s.Nom, s.Velos, s.Places)
	// }

	// demarage du serveur
	if err := demarrerServeur(":8080"); err != nil {
		fmt.Println("ERREUR serveur :", err)
		os.Exit(1)
	}
}
