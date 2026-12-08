package main

import (
	"fmt"
	"os"
)

func main() {

	m, err := recupererMeteo("https://api.open-meteo.com", 48.89, 2.20)
	if err != nil {
		fmt.Println("ERREUR", err)
		os.Exit(1)
	}
	fmt.Printf("Meteo du campus à %s: %.1f °C, vent %.1f km/h\n", m.Current.Time, m.Current.Temperature, m.Current.Vent)

	info, etat, err := recupererStations("https://velib-metropole-opendata.smovengo.cloud/opendata/Velib_Metropole")
	if err != nil {
		fmt.Println("ERREUR", err)
	}
	fmt.Println(len(info), len(etat))
}
