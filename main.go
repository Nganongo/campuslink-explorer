package main

import (
	"fmt"
	"os"
)

func main() {
	// demarage du serveur
	if err := demarrerServeur(":8080"); err != nil {
		fmt.Println("ERREUR serveur :", err)
		os.Exit(1)
	}
}
