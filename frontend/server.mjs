// Serveur de fichiers statiques uniquement.
// Aucune cle API ici : tous les appels au modele passent par le backend Go.
import express from "express";
import { fileURLToPath } from "node:url";

const PORT = process.env.PORT_FRONT || 5173;

// Chemin resolu depuis ce fichier : le serveur marche quel que soit
// le dossier depuis lequel on le lance.
const dossierPublic = fileURLToPath(new URL("./public", import.meta.url));

const app = express();
app.use(express.static(dossierPublic));

app.listen(PORT, () => {
  console.log(`Front CampusDesk sur http://localhost:${PORT}`);
});
