package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"
)

var (
	client         = &http.Client{Timeout: 5 * time.Second}
	ErrIntrouvable = errors.New("ressource introuvable")
)

// lireJSON appelle une api par adresse et range le json dans v retour nil comme tout va bien
// sinon elle renvoie une erreur
func lireJSON(adresse string, v any) error {
	req, err := http.NewRequest(http.MethodGet, adresse, nil)
	if err != nil {
		return err
	}
	// si l'api demande un token en particulier pour l'autorisatisation
	if cle := os.Getenv("API_KEY"); cle != "" {
		req.Header.Set("Authorization", "Bearer "+cle)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("appel impossible : %w", err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return ErrIntrouvable
	case resp.StatusCode != http.StatusOK:
		return fmt.Errorf("l'API a répondu %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		return fmt.Errorf("JSON illisible  : %w", err)
	}
	return nil
}
