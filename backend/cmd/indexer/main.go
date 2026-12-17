// Indexeur : calcule l'embedding de chaque passage du corpus
// et enregistre le tout dans index.json.
//
// A lancer une fois, puis a chaque modification de corpus.json :
//
//	npm run index
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"

	"campusdesk/backend/interne"
)

func main() {
	if err := godotenv.Load("../.env"); err != nil {
		log.Printf("note : ../.env non chargé (%v)", err)
	}

	corpus, err := interne.ChargerCorpus("../corpus.json")
	if err != nil {
		log.Fatalf("corpus : %v", err)
	}
	log.Printf("corpus : %d passages", len(corpus))

	index := interne.Index{ModeleEmbedding: interne.ModeleEmbedding}

	for _, p := range corpus {
		// On indexe le titre et le texte ensemble, comme demande.
		texte := p.Titre + ". " + p.Texte

		ctx, annuler := context.WithTimeout(context.Background(), 30*time.Second)
		vecteur, err := interne.Embedder(ctx, texte)
		annuler()
		if err != nil {
			log.Fatalf("%s : %v", p.ID, err)
		}

		index.Entrees = append(index.Entrees, interne.EntreeIndex{Passage: p, Vecteur: vecteur})
		log.Printf("  %-12s %4d dimensions", p.ID, len(vecteur))
	}

	fichier, err := os.Create("index.json")
	if err != nil {
		log.Fatalf("création de index.json : %v", err)
	}
	defer fichier.Close()

	encodeur := json.NewEncoder(fichier)
	encodeur.SetIndent("", "  ")
	if err := encodeur.Encode(index); err != nil {
		log.Fatalf("écriture de index.json : %v", err)
	}

	fmt.Printf("\nindex.json écrit : %d passages, modèle %s\n", len(index.Entrees), interne.ModeleEmbedding)
}
