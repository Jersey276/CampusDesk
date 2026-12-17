package interne

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
)

// NbPassages : nombre de passages transmis au modele (jour 3).
const NbPassages = 3

// Index : les passages et leurs vecteurs, tels qu'enregistres par l'indexeur.
type Index struct {
	ModeleEmbedding string        `json:"modeleEmbedding"`
	Entrees         []EntreeIndex `json:"entrees"`
}

type EntreeIndex struct {
	Passage
	Vecteur []float64 `json:"vecteur"`
}

// Resultat : un passage retrouve et son score de similarite.
type Resultat struct {
	Passage
	Score float64
}

var index Index

func ChargerIndex(chemin string) error {
	contenu, err := os.ReadFile(chemin)
	if err != nil {
		return fmt.Errorf("lecture de %s : %w (lancez « npm run index »)", chemin, err)
	}
	if err := json.Unmarshal(contenu, &index); err != nil {
		return fmt.Errorf("JSON invalide dans %s : %w", chemin, err)
	}
	if len(index.Entrees) == 0 {
		return fmt.Errorf("%s ne contient aucune entrée", chemin)
	}
	// L'index doit avoir ete calcule avec le modele utilise pour les questions.
	if index.ModeleEmbedding != ModeleEmbedding {
		return fmt.Errorf("index calculé avec %q, le serveur utilise %q : relancez « npm run index »",
			index.ModeleEmbedding, ModeleEmbedding)
	}
	return nil
}

// cosinus : score(a, b) = somme(a[i]*b[i]) / (racine(somme(a[i]²)) * racine(somme(b[i]²)))
func Cosinus(a, b []float64) (float64, error) {
	if len(a) != len(b) {
		return 0, fmt.Errorf("vecteurs de tailles différentes (%d et %d)", len(a), len(b))
	}
	if len(a) == 0 {
		return 0, fmt.Errorf("vecteurs vides")
	}

	var produit, sommeA, sommeB float64
	for i := range a {
		produit += a[i] * b[i]
		sommeA += a[i] * a[i]
		sommeB += b[i] * b[i]
	}

	normeA, normeB := math.Sqrt(sommeA), math.Sqrt(sommeB)
	if normeA == 0 || normeB == 0 {
		return 0, fmt.Errorf("vecteur de norme nulle")
	}

	return produit / (normeA * normeB), nil
}

// rechercher calcule l'embedding de la question, le compare a chaque passage
// et renvoie les NbPassages meilleurs, du score le plus eleve au plus faible.
func Rechercher(ctx context.Context, question string) ([]Resultat, error) {
	vecteurQuestion, err := Embedder(ctx, question)
	if err != nil {
		return nil, fmt.Errorf("embedding de la question : %w", err)
	}

	resultats := make([]Resultat, 0, len(index.Entrees))
	for _, entree := range index.Entrees {
		score, err := Cosinus(vecteurQuestion, entree.Vecteur)
		if err != nil {
			return nil, fmt.Errorf("passage %s : %w", entree.ID, err)
		}
		resultats = append(resultats, Resultat{Passage: entree.Passage, Score: score})
	}

	sort.Slice(resultats, func(i, j int) bool {
		return resultats[i].Score > resultats[j].Score
	})

	if len(resultats) > NbPassages {
		resultats = resultats[:NbPassages]
	}
	return resultats, nil
}

// NbEntrees : nombre de passages charges dans l'index.
func NbEntrees() int {
	return len(index.Entrees)
}
