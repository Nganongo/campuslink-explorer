package main

type Barre struct {
	Nom     string
	Velos   int
	Largeur int
	Y       int
}

func construireBarres(stations []Station) []Barre {
	if len(stations) > 10 {
		stations = stations[:10]
	}
	plusGrand := 0
	for _, s := range stations {
		if s.Velos > plusGrand {
			plusGrand = s.Velos
		}
	}
	var barres []Barre
	for i, s := range stations {
		largeur := 0
		if plusGrand > 0 {
			largeur = s.Velos * 300 / plusGrand
		}
		barres = append(barres, Barre{Nom: s.Nom, Velos: s.Velos, Largeur: largeur, Y: i * 40})
	}
	return barres
}
