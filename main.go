package main

import (
	"fmt"
	"os"
)

func main() {
	var m Meteo
	m, err := recupererMeteo("https://api.open-meteo.com", 48.89, 2.20)
	if err != nil {
		fmt.Println("ERReur", err)
		os.Exit(1)
	}
	fmt.Printf("Meteo du campus à %s: %.1f °C, vent %.1f km/h", m.Current.Time, m.Current.Temperature, m.Current.Vent)
}
