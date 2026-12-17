package interne

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Passage : un bloc de documentation du corpus.
type Passage struct {
	ID      string `json:"id"`
	Titre   string `json:"titre"`
	Version int    `json:"version"`
	Texte   string `json:"texte"`
}

// ChargerCorpus lit les passages depuis un fichier JSON.
func ChargerCorpus(chemin string) ([]Passage, error) {
	contenu, err := os.ReadFile(chemin)
	if err != nil {
		return nil, fmt.Errorf("lecture de %s : %w", chemin, err)
	}
	var corpus []Passage
	if err := json.Unmarshal(contenu, &corpus); err != nil {
		return nil, fmt.Errorf("JSON invalide dans %s : %w", chemin, err)
	}
	if len(corpus) == 0 {
		return nil, fmt.Errorf("%s ne contient aucun passage", chemin)
	}
	return corpus, nil
}

// FormaterPassages met les passages en forme pour le modele.
func FormaterPassages(passages []Resultat) string {
	blocs := make([]string, 0, len(passages))
	for _, p := range passages {
		blocs = append(blocs, fmt.Sprintf("[%s] %s (version %d)\n%s", p.ID, p.Titre, p.Version, p.Texte))
	}
	return strings.Join(blocs, "\n\n")
}
