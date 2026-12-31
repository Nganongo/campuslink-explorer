package main

import (
	"math"
	"sort"
)

type Station struct {
	ID          int64
	Nom         string
	Code        string
	Latitude    float64
	Longitude   float64
	Capacite    int
	Velos       int
	Electric    int
	Places      int
	Distance    float64
	Remplissage int
}

func fusionner(infos []InfoStation, etats []EtatStation) []Station {
	repertoire := map[int64]EtatStation{}
	var resultat []Station
	for _, e := range etats {
		repertoire[e.ID] = e
	}
	for _, info := range infos {
		etat, trouver := repertoire[info.ID]
		if !trouver {
			continue
		}
		// remplissage de la jauge des station
		pourcent := 0
		if info.Capacite > 0 {
			pourcent = etat.Velos * 100 / info.Capacite
		}
		// calcule les velo electrique
		veloElectric := 0
		for _, t := range etat.TypeDeVelos {
			veloElectric += t.Electric
		}
		resultat = append(resultat, Station{
			ID:          info.ID,
			Nom:         info.Nom,
			Code:        info.Code,
			Latitude:    info.Latitude,
			Longitude:   info.Longitude,
			Capacite:    info.Capacite,
			Velos:       etat.Velos,
			Places:      etat.Places,
			Remplissage: pourcent,
			Electric:    veloElectric,
		})
	}
	return resultat
}

func distance(lat1, lon1, lat2, lon2 float64) float64 {
	const RayonTerre = 6371000.0
	rad := math.Pi / 180
	// ecart de l'est ouest
	x := (lon2 - lon1) * rad * math.Cos((lat1+lat2)/2*rad)
	// ecart nord sud
	y := (lat2 - lat1) * rad
	return RayonTerre * math.Sqrt(x*x+y*y)
}

func filtrer(stations []Station, lat, lon, rayon float64, minVelos int) []Station {
	var procheStation []Station

	for i := range stations {
		stations[i].Distance = distance(lat, lon, stations[i].Latitude, stations[i].Longitude)
		if stations[i].Distance > rayon {
			continue
		}
		if stations[i].Velos < minVelos {
			continue
		}
		procheStation = append(procheStation, stations[i])
	}
	sort.Slice(procheStation, func(i, j int) bool {
		return procheStation[i].Distance < procheStation[j].Distance
	})
	return procheStation
}

func filtrerElectrique(Stations []Station, actif bool) []Station {

	if !actif {
		return Stations
	}
	var resultat []Station
	for _, s := range Stations {
		if s.Electric > 0 {
			resultat = append(resultat, s)
		}
	}
	return resultat
}
