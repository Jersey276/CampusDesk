package interne

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// Appel de l'API Google Gemini (generateContent), sans SDK :
// le format de requete est assez simple pour tenir dans un fichier.

const urlGemini = "https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent"

type requeteGemini struct {
	SystemInstruction *contenu  `json:"systemInstruction,omitempty"`
	Contents          []contenu `json:"contents"`
}

type contenu struct {
	Parts []part `json:"parts"`
}

type part struct {
	Text string `json:"text"`
}

type reponseGemini struct {
	Candidates []struct {
		Content      contenu `json:"content"`
		FinishReason string  `json:"finishReason"`
	} `json:"candidates"`
	UsageMetadata struct {
		TotalTokenCount int `json:"totalTokenCount"`
	} `json:"usageMetadata"`
	Error *struct {
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error"`
}

type ResultatModele struct {
	Texte  string
	Tokens int
}

// DelaiModele : delai maximal accorde a un appel au modele.
const DelaiModele = 30 * time.Second

var clientHTTP = &http.Client{Timeout: DelaiModele}

// interroger envoie l'instruction systeme et la question au modele.
func Interroger(ctx context.Context, instruction, question string) (ResultatModele, error) {
	var vide ResultatModele

	cle := os.Getenv("GEMINI_API_KEY")
	modele := os.Getenv("GEMINI_MODEL")
	if cle == "" || modele == "" {
		return vide, fmt.Errorf("GEMINI_API_KEY ou GEMINI_MODEL absent de .env")
	}

	corps, err := json.Marshal(requeteGemini{
		SystemInstruction: &contenu{Parts: []part{{Text: instruction}}},
		Contents:          []contenu{{Parts: []part{{Text: question}}}},
	})
	if err != nil {
		return vide, err
	}

	url := fmt.Sprintf(urlGemini, modele)
	requete, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(corps))
	if err != nil {
		return vide, err
	}
	requete.Header.Set("Content-Type", "application/json")
	// La cle part dans un en-tete, jamais dans l'URL (qui finirait dans les journaux).
	requete.Header.Set("x-goog-api-key", cle)

	reponseHTTP, err := clientHTTP.Do(requete)
	if err != nil {
		return vide, err
	}
	defer reponseHTTP.Body.Close()

	var analysee reponseGemini
	if err := json.NewDecoder(reponseHTTP.Body).Decode(&analysee); err != nil {
		return vide, fmt.Errorf("réponse illisible (HTTP %d) : %w", reponseHTTP.StatusCode, err)
	}
	if analysee.Error != nil {
		return vide, fmt.Errorf("API %s : %s", analysee.Error.Status, analysee.Error.Message)
	}
	if reponseHTTP.StatusCode != http.StatusOK {
		return vide, fmt.Errorf("API a répondu HTTP %d", reponseHTTP.StatusCode)
	}
	if len(analysee.Candidates) == 0 {
		return vide, fmt.Errorf("aucune réponse renvoyée par le modèle")
	}

	var texte strings.Builder
	for _, p := range analysee.Candidates[0].Content.Parts {
		texte.WriteString(p.Text)
	}

	return ResultatModele{
		Texte:  strings.TrimSpace(texte.String()),
		Tokens: analysee.UsageMetadata.TotalTokenCount,
	}, nil
}

// --- Embeddings (jour 3) ---

const urlEmbedding = "https://generativelanguage.googleapis.com/v1beta/models/%s:embedContent"

type requeteEmbedding struct {
	Model   string  `json:"model"`
	Content contenu `json:"content"`
}

type reponseEmbedding struct {
	Embedding struct {
		Values []float64 `json:"values"`
	} `json:"embedding"`
	Error *struct {
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error"`
}

// ModeleEmbedding est le modele utilise pour l'index et les questions.
// Les deux doivent imperativement etre calcules avec le meme modele.
const ModeleEmbedding = "gemini-embedding-001"

// embedder calcule le vecteur d'un texte.
func Embedder(ctx context.Context, texte string) ([]float64, error) {
	cle := os.Getenv("GEMINI_API_KEY")
	if cle == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY absent de .env")
	}

	corps, err := json.Marshal(requeteEmbedding{
		Model:   "models/" + ModeleEmbedding,
		Content: contenu{Parts: []part{{Text: texte}}},
	})
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf(urlEmbedding, ModeleEmbedding)
	requete, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(corps))
	if err != nil {
		return nil, err
	}
	requete.Header.Set("Content-Type", "application/json")
	requete.Header.Set("x-goog-api-key", cle)

	reponseHTTP, err := clientHTTP.Do(requete)
	if err != nil {
		return nil, err
	}
	defer reponseHTTP.Body.Close()

	var analysee reponseEmbedding
	if err := json.NewDecoder(reponseHTTP.Body).Decode(&analysee); err != nil {
		return nil, fmt.Errorf("réponse illisible (HTTP %d) : %w", reponseHTTP.StatusCode, err)
	}
	if analysee.Error != nil {
		return nil, fmt.Errorf("API %s : %s", analysee.Error.Status, analysee.Error.Message)
	}
	if len(analysee.Embedding.Values) == 0 {
		return nil, fmt.Errorf("vecteur vide renvoyé par l'API")
	}

	return analysee.Embedding.Values, nil
}
