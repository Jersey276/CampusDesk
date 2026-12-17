package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"campusdesk/backend/interne"
)

const limiteCaracteres = 1000

type requeteQuestion struct {
	Question *json.RawMessage `json:"question"`
	Prompt   string           `json:"prompt"`
}

type passageRendu struct {
	ID    string  `json:"id"`
	Titre string  `json:"titre"`
	Score float64 `json:"score"`
}

type reponseOK struct {
	Reponse  string         `json:"reponse"`
	Prompt   string         `json:"prompt"`
	Passages []passageRendu `json:"passages"`
	DureeMs  int64          `json:"dureeMs"`
	Tokens   any            `json:"tokens"`
	Alerte   string         `json:"alerte,omitempty"`
}

func ecrireJSON(w http.ResponseWriter, code int, valeur any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(valeur)
}

func erreur(w http.ResponseWriter, code int, message string) {
	ecrireJSON(w, code, map[string]string{"erreur": message})
}

// cors autorise le front, servi sur une autre origine (port 5173).
func cors(suivant http.HandlerFunc) http.HandlerFunc {
	origine := os.Getenv("ORIGINE_FRONT")
	if origine == "" {
		origine = "http://localhost:5173"
	}
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origine)
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Vary", "Origin")
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		suivant(w, r)
	}
}

// verifierCitations controle que les identifiants cites par le modele
// font bien partie des passages envoyes. Un modele peut citer une source
// qu'il n'a pas recue : il faut le detecter, pas le supposer.
func verifierCitations(reponse string, passages []interne.Resultat) []string {
	envoyes := make(map[string]bool, len(passages))
	for _, p := range passages {
		envoyes[p.ID] = true
	}

	var inconnus []string
	vus := make(map[string]bool)
	for _, mot := range strings.FieldsFunc(reponse, func(r rune) bool {
		return !((r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-')
	}) {
		// Un identifiant ressemble a AUTH-01 : lettres, tiret, chiffres.
		if !strings.Contains(mot, "-") || len(mot) < 4 {
			continue
		}
		if envoyes[mot] || vus[mot] {
			continue
		}
		vus[mot] = true
		inconnus = append(inconnus, mot)
	}
	return inconnus
}

func gererQuestion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		erreur(w, http.StatusMethodNotAllowed, "Utilisez POST.")
		return
	}

	var corps requeteQuestion
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&corps); err != nil {
		erreur(w, http.StatusBadRequest, "Corps JSON invalide.")
		return
	}

	// Validation : uniquement du texte, espaces retires, ni vide ni trop long.
	if corps.Question == nil {
		erreur(w, http.StatusBadRequest, "Le champ question doit être du texte.")
		return
	}
	var brut string
	if err := json.Unmarshal(*corps.Question, &brut); err != nil {
		erreur(w, http.StatusBadRequest, "Le champ question doit être du texte.")
		return
	}

	question := strings.TrimSpace(brut)
	if question == "" {
		erreur(w, http.StatusBadRequest, "La question est vide.")
		return
	}
	// On compte les caracteres, pas les octets : "é" ne doit compter que pour un.
	if n := len([]rune(question)); n > limiteCaracteres {
		erreur(w, http.StatusBadRequest,
			fmt.Sprintf("La question dépasse %d caractères (%d).", limiteCaracteres, n))
		return
	}

	choix, instruction := prompt(corps.Prompt)

	// Le delai de 30 s couvre la recherche ET la generation.
	ctx, annuler := context.WithTimeout(r.Context(), interne.DelaiModele)
	defer annuler()

	debut := time.Now()

	passages, err := interne.Rechercher(ctx, question)
	if err != nil {
		log.Printf("erreur recherche : %v", err)
		repondreErreur(w, err)
		return
	}

	entree := "Passages :\n\n" + interne.FormaterPassages(passages) + "\n\nQuestion : " + question
	resultat, err := interne.Interroger(ctx, instruction, entree)
	duree := time.Since(debut).Milliseconds()

	if err != nil {
		// La cle API ne doit jamais partir vers le navigateur : on ne renvoie qu'un message court.
		log.Printf("erreur appel modèle : %v", err)
		repondreErreur(w, err)
		return
	}

	rendus := make([]passageRendu, 0, len(passages))
	for _, p := range passages {
		rendus = append(rendus, passageRendu{ID: p.ID, Titre: p.Titre, Score: p.Score})
	}

	var tokens any = resultat.Tokens
	if resultat.Tokens == 0 {
		tokens = "non disponible"
	}

	var alerte string
	if inconnus := verifierCitations(resultat.Texte, passages); len(inconnus) > 0 {
		alerte = "Sources citées mais non transmises : " + strings.Join(inconnus, ", ")
		log.Printf("citation hors passages : %v (question : %q)", inconnus, question)
	}

	ecrireJSON(w, http.StatusOK, reponseOK{
		Reponse:  resultat.Texte,
		Prompt:   choix,
		Passages: rendus,
		DureeMs:  duree,
		Tokens:   tokens,
		Alerte:   alerte,
	})
}

func repondreErreur(w http.ResponseWriter, err error) {
	if errors.Is(err, context.DeadlineExceeded) || os.IsTimeout(err) {
		erreur(w, http.StatusGatewayTimeout, "Le modèle n'a pas répondu dans les 30 secondes.")
		return
	}
	erreur(w, http.StatusBadGateway, "Le service est momentanément indisponible.")
}

func main() {
	// .env est a la racine du projet, un niveau au-dessus de backend/.
	if err := godotenv.Load("../.env"); err != nil {
		log.Printf("note : ../.env non chargé (%v)", err)
	}
	if err := interne.ChargerIndex("index.json"); err != nil {
		log.Fatalf("index : %v", err)
	}
	log.Printf("index chargé : %d passages (modèle %s)", interne.NbEntrees(), interne.ModeleEmbedding)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	http.HandleFunc("/api/question", cors(gererQuestion))

	log.Printf("API CampusDesk sur http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
