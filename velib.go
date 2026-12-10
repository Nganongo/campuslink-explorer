package main

import (
	"fmt"
)

type InfoStation struct {
	ID        int64   `json:"station_id"`
	Nom       string  `json:"name"`
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"lon"`
	Capacite  int     `json:"capacity"`
	Code      string  `json:"stationCode"`
}

type ReponseInfo struct {
	Data struct {
		Stations []InfoStation `json:"stations"`
	} `json:"data"`
}

type EtatStation struct {
	ID          int64 `json:"station_id"`
	Velos       int   `json:"num_bikes_available"`
	Places      int   `json:"num_docks_available"`
	TypeDeVelos []struct {
		Mecanique int `json:"mechanical"`
		Electric  int `json:"ebike"`
	} `json:"num_bikes_available_types"`
}

type ReponseEtat struct {
	Data struct {
		Stations []EtatStation `json:"stations"`
	} `json:"data"`
}

func recupererStations(baseURL string) ([]InfoStation, []EtatStation, error) {
	var infos ReponseInfo
	var etats ReponseEtat
	if err := lireJSON(baseURL+"/station_information.json", &infos); err != nil {
		return nil, nil, fmt.Errorf("Velib infos: %w", err)
	}
	if err := lireJSON(baseURL+"/station_status.json", &etats); err != nil {
		return nil, nil, fmt.Errorf("Velib Etats: %w", err)
	}
	return infos.Data.Stations, etats.Data.Stations, nil
}
