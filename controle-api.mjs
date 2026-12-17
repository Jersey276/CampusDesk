import "dotenv/config";
import OpenAI from "openai";
const client = new OpenAI({ timeout: 30000, maxRetries: 0 });
const resultat = await client.responses.create({
  model: process.env.OPENAI_MODEL,
  input: "Réponds uniquement par le mot Bonjour.",
});
console.log(resultat.output_text);
