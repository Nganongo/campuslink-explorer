package main

import (
	"fmt"
	"net/url"
	"strconv"
)

type Commune struct {
	Nom          string   `json:"nom"`
	Code         string   `json:"code"`
	CodesPostaux []string `json:"codesPostaux"`
	Population   int      `json:"population"`
}

// trouve la commune qui contient le point (lat, lon) avec l'API Géo
func recupererCommune(lat, lon float64) (Commune, error) {
	p := url.Values{}
	p.Set("lat", strconv.FormatFloat(lat, 'f', -1, 64))
	p.Set("lon", strconv.FormatFloat(lon, 'f', -1, 64))
	p.Set("fields", "nom,code,codesPostaux,population")
	var liste []Commune // l'API renvoie une LISTE
	if err := lireJSON("https://geo.api.gouv.fr/communes?"+p.Encode(), &liste); err != nil {
		return Commune{}, fmt.Errorf("API Géo : %w", err)
	}
	if len(liste) == 0 {
		return Commune{}, ErrIntrouvable
	}
	return liste[0], nil
}
