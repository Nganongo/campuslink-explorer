package main

import (
	"sort"
	"strings"
)

// garde les stations dont le nom OU le code contient le texte cherché
func rechercher(stations []Station, q string) []Station {
	if q == "" {
		return stations
	}
	q = strings.ToLower(q)
	var resultat []Station
	for _, s := range stations {
		nom := strings.ToLower(s.Nom)
		if strings.Contains(nom, q) || strings.Contains(s.Code, q) {
			resultat = append(resultat, s)
		}
	}
	return resultat
}

func trier(stations []Station, tri string) {
	if tri == "velos" {
		sort.Slice(stations, func(i, j int) bool {
			return stations[i].Velos > stations[j].Velos
		})
	}
	// sinon on ne touche à rien : c'est déjà trié par distance
}

func paginer(stations []Station, page, parPage int) []Station {
	debut := (page - 1) * parPage
	if debut >= len(stations) {
		return nil
	}
	fin := debut + parPage
	if fin > len(stations) {
		fin = len(stations)
	}
	return stations[debut:fin]
}
