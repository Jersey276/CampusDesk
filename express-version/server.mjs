import "dotenv/config";
import express from "express";
import OpenAI from "openai";
import { readFileSync } from "node:fs";
import { PROMPTS, PROMPT_PAR_DEFAUT } from "./prompts.mjs";

const PORT = process.env.PORT || 3000;
const LIMITE_CARACTERES = 1000;
const DELAI_MS = 30000;

// Jour 2 : on envoie deux passages fixes.
// Jour 3 : cette fonction sera remplacee par une recherche par embeddings.
const corpus = JSON.parse(readFileSync(new URL("../corpus.json", import.meta.url), "utf8"));
const PASSAGES_FIXES = ["AUTH-01", "AUTH-02"];

function rechercher() {
  return corpus.filter((p) => PASSAGES_FIXES.includes(p.id));
}

function formaterPassages(passages) {
  return passages
    .map((p) => `[${p.id}] ${p.titre} (version ${p.version})\n${p.texte}`)
    .join("\n\n");
}

const client = new OpenAI({ timeout: DELAI_MS, maxRetries: 0 });
const app = express();

app.use(express.json({ limit: "32kb" }));
app.use(express.static("public"));

app.post("/api/question", async (req, res) => {
  // Validation : uniquement du texte, espaces retires, ni vide ni trop long.
  const brut = req.body?.question;
  if (typeof brut !== "string") {
    return res.status(400).json({ erreur: "Le champ question doit être du texte." });
  }

  const question = brut.trim();
  if (question.length === 0) {
    return res.status(400).json({ erreur: "La question est vide." });
  }
  if (question.length > LIMITE_CARACTERES) {
    return res.status(400).json({
      erreur: `La question dépasse ${LIMITE_CARACTERES} caractères (${question.length}).`,
    });
  }

  const choix = req.body?.prompt === "A" ? "A" : PROMPT_PAR_DEFAUT;
  const passages = rechercher(question);
  const debut = Date.now();

  try {
    const resultat = await client.responses.create({
      model: process.env.OPENAI_MODEL,
      instructions: PROMPTS[choix],
      input: `Passages :\n\n${formaterPassages(passages)}\n\nQuestion : ${question}`,
    });

    res.json({
      reponse: resultat.output_text,
      prompt: choix,
      passages: passages.map((p) => ({ id: p.id, titre: p.titre })),
      dureeMs: Date.now() - debut,
      tokens: resultat.usage?.total_tokens ?? "non disponible",
    });
  } catch (err) {
    // La cle API ne doit jamais partir vers le navigateur : on ne renvoie qu'un message court.
    console.error("Erreur appel modèle :", err?.message ?? err);
    const expire = err?.name === "APIUserAbortError" || /timeout/i.test(err?.message ?? "");
    res.status(expire ? 504 : 502).json({
      erreur: expire
        ? "Le modèle n'a pas répondu dans les 30 secondes."
        : "Le service est momentanément indisponible.",
    });
  }
});

app.listen(PORT, () => {
  console.log(`CampusDesk sur http://localhost:${PORT}`);
});
