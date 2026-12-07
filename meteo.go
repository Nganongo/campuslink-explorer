package main

import (
	"fmt"
	"net/url"
	"strconv"
)

type Meteo struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Current   struct {
		Temperature float64 `json:"temperature_2m"`
		Time        string  `json:"time"`
		Vent        float64 `json:"wind_speed_10m"`
	} `json:"current"`
}

func recupererMeteo(baseUrl string, lat, lon float64) (Meteo, error) {
	parametre := url.Values{}
	parametre.Set("latitude", strconv.FormatFloat(lat, 'f', -1, 64))
	parametre.Set("longitude", strconv.FormatFloat(lon, 'f', -1, 64))
	parametre.Set("current", "temperature_2m,wind_speed_10m")
	parametre.Set("timezone", "Europe/Paris")
	var m Meteo
	Url := baseUrl + "/v1/forecast?" + parametre.Encode()

	if err := lireJSON(Url, &m); err != nil {
		return Meteo{}, fmt.Errorf("Meteo : %w", err)
	}
	return m, nil
}
