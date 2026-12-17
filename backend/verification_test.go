package main

import (
	"testing"

	"campusdesk/backend/interne"
)

func TestVerifierCitations(t *testing.T) {
	envoyes := []interne.Resultat{
		{Passage: interne.Passage{ID: "AUTH-01"}},
		{Passage: interne.Passage{ID: "AUTH-02"}},
	}

	cas := []struct {
		nom     string
		reponse string
		attendu int
	}{
		{"aucune citation", "Le lien expire après 30 minutes.", 0},
		{"citations valides", "Voir [AUTH-01] et [AUTH-02].", 0},
		{"citation inventée", "Voir [EXPORT-01].", 1},
		{"mélange", "Voir [AUTH-01] et [ACCES-01].", 1},
		{"doublon non compté deux fois", "[ACCES-01] puis [ACCES-01].", 1},
	}

	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			if n := len(verifierCitations(c.reponse, envoyes)); n != c.attendu {
				t.Errorf("%d identifiant(s) inconnu(s), attendu %d", n, c.attendu)
			}
		})
	}
}
