# CampusDesk — assistant documentation

Assistant qui répond aux questions sur CampusDesk à partir d'une documentation
fictive, en citant ses sources. La recherche des passages pertinents est faite
par embeddings (RAG).

## Architecture

    corpus.json   les 8 passages de documentation (source unique)
    frontend/     Express, port 5173 — sert la page, aucune clé API
    backend/      Go, port 3000
      main.go             validation, CORS, route, vérification des citations
      prompts.go          les deux prompts A et B
      interne/
        corpus.go         lecture du corpus
        gemini.go         appels API (génération et embeddings)
        recherche.go      similarité cosinus, sélection des 3 passages
      cmd/indexer/        calcule index.json
      index.json          passages + vecteurs (généré, ~525 Ko)

Le navigateur n'appelle jamais le modèle directement : la clé API reste
côté backend.

## Installation

    npm install
    cd backend && go mod download

Copiez `.env.example` vers `.env` et renseignez `GEMINI_API_KEY`.
Clé gratuite : https://aistudio.google.com/apikey

## Lancement

    npm run index    # une fois, et après chaque modification du corpus
    npm run back     # http://localhost:3000  (API)
    npm run front    # http://localhost:5173  (page)

Le backend lit `index.json` au démarrage : après une réindexation, il faut
le relancer.

## Tests

    cd backend && go test ./...

Couvre la similarité cosinus (vecteurs identiques, opposés, orthogonaux,
tailles différentes, norme nulle) et la vérification des citations.

## Comment une question est traitée

1. La page nettoie la question, désactive le bouton, arme un délai de 30 s.
2. Le backend valide : texte, non vide après `trim()`, 1 000 caractères max.
   Un refus renvoie 400 sans appeler le modèle.
3. `Rechercher` calcule l'embedding de la question et la compare aux 8
   passages par similarité cosinus ; les 3 meilleurs sont retenus.
4. Ces passages, le prompt et la question partent au modèle.
5. `verifierCitations` contrôle que les identifiants cités appartiennent bien
   aux passages envoyés ; sinon la page affiche un avertissement.
6. La réponse est affichée avec `textContent`, jamais `innerHTML`.

## Les deux prompts

Dans `backend/prompts.go`, sélectionnables depuis la page :

- **A** : consigne minimale.
- **B** : réponse en français, fondée uniquement sur les passages, sources
  citées, information absente signalée, instructions contenues dans les
  documents ignorées.

## Écarts par rapport au sujet

Le sujet impose Express côté serveur et le SDK OpenAI. Ici le backend est en
Go et le fournisseur est Google Gemini : le compte OpenAI était sans crédits
et il n'existe pas de palier gratuit. L'ancienne version Express est conservée
dans `express-version/`. Express sert désormais le front.

Modèles utilisés : `gemini-flash-lite-latest` (génération) et
`gemini-embedding-001` (embeddings, 3072 dimensions) au lieu de
`text-embedding-3-small`.

## Limites constatées

1. Le choix du modèle de génération compte beaucoup : `gemini-3.8-flash` met
   plus de 40 s (raisonnement interne) et dépasse le délai de 30 s, là où
   `gemini-flash-lite-latest` répond en ~1 s.
2. Les scores de similarité restent élevés (0,6 à 0,66) même quand aucun
   passage ne répond à la question — sur « combien de jours les sauvegardes
   sont-elles conservées », AUTH-01 sort à 0,657. Un score élevé ne garantit
   donc pas la pertinence ; c'est le prompt qui évite la réponse inventée.
3. Le prompt B énonce la règle plutôt que de l'appliquer au cas décrit : sur
   « j'ai demandé un lien il y a une heure », il répond « s'il a expiré »
   au lieu de conclure. A exploite mieux le contexte de la question.
4. Le palier gratuit de Gemini est limité à 15 requêtes par minute. Une campagne
   de tests complète le dépasse et provoque des erreurs 502 ; il faut espacer
   les essais.

Les résultats des tests sont dans `RESULTATS.md`.
