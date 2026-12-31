package main

type DonneeCatalogue struct {
	Stations   []Station
	Total      int    // nombre de résultats avant découpage en pages
	Q          string // texte recherché
	Rayon      int
	Min        int
	Tri        string
	Electrique bool
	Page       int
	ParPage    int
	PagePrec   int // 0 = pas de page précédente
	PageSuiv   int // 0 = pas de page suivante
}
