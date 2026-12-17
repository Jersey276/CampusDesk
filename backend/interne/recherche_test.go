package interne

import "testing"

func TestCosinus(t *testing.T) {
	cas := []struct {
		nom     string
		a, b    []float64
		attendu float64
		erreur  bool
	}{
		{nom: "vecteurs identiques", a: []float64{1, 0, 0}, b: []float64{1, 0, 0}, attendu: 1},
		{nom: "vecteurs opposés", a: []float64{1, 0}, b: []float64{-1, 0}, attendu: -1},
		{nom: "vecteurs orthogonaux", a: []float64{1, 0}, b: []float64{0, 1}, attendu: 0},
		{nom: "même direction, normes différentes", a: []float64{3, 4}, b: []float64{6, 8}, attendu: 1},
		{nom: "tailles différentes", a: []float64{1, 0}, b: []float64{1, 0, 0}, erreur: true},
		{nom: "norme nulle", a: []float64{0, 0}, b: []float64{1, 0}, erreur: true},
		{nom: "vecteurs vides", a: []float64{}, b: []float64{}, erreur: true},
	}

	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			score, err := Cosinus(c.a, c.b)
			if c.erreur {
				if err == nil {
					t.Fatalf("erreur attendue, obtenu score %v", score)
				}
				return
			}
			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}
			if diff := score - c.attendu; diff > 1e-9 || diff < -1e-9 {
				t.Errorf("score = %v, attendu %v", score, c.attendu)
			}
		})
	}
}
