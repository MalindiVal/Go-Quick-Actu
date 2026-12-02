# Go-Quick-Actu

API REST en Go qui **agrège l'actualité française** depuis des médias, des annonces officielles, des réseaux sociaux et des déclarations de partis politiques, **analyse chaque contenu avec une IA locale** et produit des **synthèses multi-sources** : les faits communs, puis la façon dont chaque source traite l'information.

## Fonctionnalités

- **Agrégation RSS/Atom** de 26 sources de quatre types (`type` dans l'API) :
  - `media` : France Info, Le Figaro, Le Monde, Libération, 20 Minutes, L'Express, BFM TV, France 24, RFI et Ouest-France, chacun avec une orientation éditoriale indicative ;
  - `official` : communiqués de l'Assemblée nationale et du Sénat, Conseil constitutionnel, ministères de l'Économie et de la Transition écologique, INSEE ;
  - `social` : hashtags #actualite et #politique sur Mastodon (piaille.fr), communauté c/france sur Lemmy (jlai.lu) ;
  - `party` : déclarations publiées sur le site officiel de Lutte ouvrière, La France insoumise, du Parti socialiste, des Écologistes, du MoDem, des Républicains et de Debout la France. Le RN, le PCF, Renaissance, Reconquête et Horizons n'y figurent pas : ils ne publient pas de flux RSS accessible.
- **Analyse IA** de chaque contenu : extraction de 5 mots-clés et classement dans un des 10 sujets (Politique, Économie, International, Société, Sport, Culture, Sciences & Tech, Santé, Environnement, Faits divers).
- **Synthèse multi-sources** pour un mot-clé :
  - un résumé neutre des faits communs ;
  - pour chaque source, l'angle choisi, ce qui est mis en avant ou passé sous silence, et le vocabulaire employé. Le modèle sait qu'une annonce officielle reflète le point de vue de l'institution, qu'une publication sur un réseau social n'est pas vérifiée, et qu'une déclaration de parti est partisane : il l'attribue au parti au lieu de la présenter comme un fait.
- **IA locale** : un modèle servi par [Ollama](https://ollama.com) (`qwen3.5:4b` par défaut). Aucune donnée ne sort de la machine. Claude puis OpenAI servent de repli, seulement si leur clé API est renseignée.
- **Agrégation incrémentale** : les articles déjà analysés ne sont pas renvoyés à l'IA. Au plus 20 articles par flux et par passage (`MAX_ITEMS_PER_FEED`).

## Stack technique

| Domaine | Outil |
|---|---|
| Langage | Go 1.25 |
| Serveur HTTP | [Gin](https://github.com/gin-gonic/gin) |
| Lecture RSS | [gofeed](https://github.com/mmcdole/gofeed) |
| Base de données | PostgreSQL ([lib/pq](https://github.com/lib/pq)) |
| IA | [Ollama](https://ollama.com) (local), [SDK Anthropic](https://github.com/anthropics/anthropic-sdk-go) et [SDK OpenAI](https://github.com/openai/openai-go) (repli) |
| Automatisation | [n8n](https://n8n.io) |
| Déploiement | Docker, Docker Compose, GitHub Actions, GitHub Container Registry |

## Architecture

```
.
├── main.go              # Point d'entrée : charge .env, connecte la base, lance le serveur
├── routes/              # Déclaration des routes HTTP
├── controllers/         # Handlers HTTP (articles, sources, sujets, synthèse, auth)
├── articledao/          # Accès aux articles en base (lecture, écriture)
├── db/                  # Connexion PostgreSQL, création du schéma, schema.sql
├── ia/                  # Analyse et synthèse (Ollama, repli Claude/OpenAI)
├── rss/                 # Lecture des flux et conversion en articles
├── sources/             # Liste des sources agrégées et leur type (source de vérité)
├── topics/              # Liste des sujets (source de vérité)
└── models/              # Modèle Article
```

Au démarrage, l'application crée le schéma PostgreSQL si besoin et remplit les tables `sources` et `topics`.

## Démarrage rapide avec Docker Compose

[`compose.yaml`](compose.yaml) lance toute la pile : l'API, PostgreSQL et Ollama. Seul Docker est nécessaire.

```bash
cp .env.example .env        # puis renseigner ADMIN_API_KEY
docker compose up -d --build
```

Au premier lancement, le service `ollama-pull` télécharge le modèle (environ 3 Go). L'API démarre une fois le modèle disponible. Les données (base et modèle) sont gardées dans des volumes Docker.

```bash
docker compose logs -f app  # suivre l'agrégation
docker compose down         # arrêter (ajouter -v pour effacer les données)
```

Sans GPU, le modèle tourne sur le processeur : une agrégation complète prend du temps. Avec une carte NVIDIA, décommente le bloc `deploy` du service `ollama`.

## Automatisation avec n8n

La pile Docker Compose inclut [n8n](https://n8n.io), sur `http://localhost:5678`. Au premier lancement, les workflows de [`n8n/workflows/`](n8n/workflows) sont importés automatiquement :

| Workflow | Rôle |
|---|---|
| **Agrégation planifiée** | Toutes les 2 heures, appelle `POST /aggregate`. Une réponse `409` (agrégation déjà en cours) est normale. Toute autre erreur (clé invalide, API arrêtée…) fait échouer l'exécution, visible dans l'historique de n8n. |
| **Synthèse à la demande** | Webhook `GET http://localhost:5678/webhook/synthese?keyword=climat&limit=8`, qui relaie `GET /synthesis`. Pratique pour brancher d'autres automatisations (e-mail, Slack, Telegram…). |

Mise en route :

1. Renseigne `ADMIN_API_KEY` dans `.env` : n8n s'en sert pour appeler `/aggregate`.
2. Ouvre `http://localhost:5678` et crée le compte propriétaire.
3. Active les deux workflows dans l'interface. Ils sont importés désactivés.

Les workflows ne sont importés qu'une fois, pour ne pas écraser tes modifications faites dans l'interface. Pour repartir des fichiers du dépôt : `docker compose down`, `docker volume rm` sur le volume `n8n_data` du projet, puis `docker compose up -d`. La fréquence de l'agrégation se règle dans le nœud « Toutes les 2 heures ».

## Prérequis (sans Docker)

- [Go 1.25+](https://go.dev/dl/)
- [PostgreSQL](https://www.postgresql.org/download/) avec une base `quickactu`
- [Ollama](https://ollama.com/download) avec le modèle : `ollama pull qwen3.5:4b`
- Facultatif : une clé API [Anthropic](https://console.anthropic.com/) ou [OpenAI](https://platform.openai.com/), pour le repli

## Installation

```bash
git clone https://github.com/MalindiVal/Go-Quick-Actu.git
cd Go-Quick-Actu
go mod download
```

Crée la base de données. Les tables, elles, sont créées automatiquement au démarrage :

```bash
psql -U postgres -c "CREATE DATABASE quickactu;"
```

## Configuration

Copie le modèle de configuration, puis remplis les valeurs dans `.env` :

```bash
cp .env.example .env
```

| Variable | Rôle | Défaut |
|---|---|---|
| `IA_PROVIDER` | Modèle principal : `local`, `claude` ou `openai` | `local` |
| `OLLAMA_HOST` | Adresse du serveur Ollama | `http://localhost:11434` |
| `OLLAMA_MODEL` | Modèle local utilisé | `qwen3.5:4b` |
| `ANTHROPIC_API_KEY` | Clé API Claude, pour le repli (ou en principal) | facultative |
| `OPENAI_API_KEY` | Clé API OpenAI, dernier repli | facultative |
| `MAX_ITEMS_PER_FEED` | Articles pris au plus par flux et par agrégation | `20` |
| `ADMIN_API_KEY` | Clé qui protège `POST /aggregate` (en-tête `X-API-Key`) | sans elle, la route est désactivée |
| `DATABASE_URL` | URL PostgreSQL complète, prioritaire sur les variables `DB_*` | — |
| `DB_HOST` | Hôte PostgreSQL | `localhost` |
| `DB_PORT` | Port | `5432` |
| `DB_USER` | Utilisateur | `postgres` |
| `DB_PASSWORD` | Mot de passe | `root` |
| `DB_NAME` | Nom de la base | `quickactu` |
| `DB_SSLMODE` | Mode SSL | `disable` |

Le fichier `.env` est ignoré par git. Ne mets jamais de vraie clé dans `.env.example` ni dans un autre fichier commité.

## Lancement

### En local

```bash
go run .
```

Le serveur écoute sur `http://localhost:8080`.

### Avec Docker, image seule

Voir plus haut pour la pile complète avec Docker Compose.

```bash
docker build -t go-quick-actu .
docker run -p 8080:8080 --env-file .env go-quick-actu
```

Ou avec l'image publiée par la CI :

```bash
docker run -p 8080:8080 --env-file .env ghcr.io/malindival/go-quick-actu:latest
```

Dans un conteneur, `localhost` désigne le conteneur lui-même. Pour joindre un PostgreSQL ou un Ollama installé sur ta machine, utilise `DB_HOST=host.docker.internal` et `OLLAMA_HOST=http://host.docker.internal:11434`.

## API

| Méthode | Route | Description |
|---|---|---|
| `POST` | `/aggregate` | Lance une agrégation en arrière-plan (protégée par clé) |
| `GET` | `/articles` | Liste les articles, du plus récent au plus ancien |
| `GET` | `/sources` | Liste les sources, leur type et leur orientation |
| `GET` | `/topics` | Liste les sujets |
| `GET` | `/synthesis?keyword=…&limit=…` | Synthèse multi-sources pour un mot-clé |

### Lancer une agrégation

```bash
curl -X POST -H "X-API-Key: <ADMIN_API_KEY>" http://localhost:8080/aggregate
```

| Code | Signification |
|---|---|
| `202` | Agrégation lancée en arrière-plan. Le bilan est écrit dans les logs du serveur. |
| `401` | Clé absente ou invalide |
| `409` | Une agrégation est déjà en cours |
| `503` | `ADMIN_API_KEY` n'est pas configurée |

### Obtenir une synthèse

```bash
curl "http://localhost:8080/synthesis?keyword=climat&limit=8"
```

- `keyword` est obligatoire. La recherche ne tient pas compte des majuscules.
- `limit` est facultatif : 8 par défaut, 20 au maximum.

Exemple de réponse :

```json
{
  "keyword": "climat",
  "articles_used": [ { "title": "…", "source": "Le Monde", "source_type": "media", "topic": "Environnement", "keywords": ["…"] } ],
  "synthesis": {
    "summary": "Synthèse neutre des faits communs…",
    "perspectives": [
      {
        "source": "Le Monde",
        "political_leaning": "Centre gauche",
        "viewpoint": "Comment ce média traite l'information…"
      }
    ]
  }
}
```

## CI/CD

Le workflow [`.github/workflows/deploy.yml`](.github/workflows/deploy.yml) :

- **à chaque push et pull request sur `main`** : vérifie le formatage (`gofmt`), lance `go vet` et compile le projet ;
- **à chaque push sur `main`** : construit l'image Docker et la publie sur GitHub Container Registry, avec les tags `latest` et `sha-<commit>`.

## À propos des orientations politiques

Pour les annonces officielles et les réseaux sociaux, l'orientation indique la nature de la source plutôt qu'une position politique. Pour les partis, elle reprend leur positionnement couramment admis.

Les partis présents ne représentent pas tout l'échiquier : plusieurs partis majeurs, dont le RN et Renaissance, manquent faute de flux accessible. Une synthèse peut donc refléter les positions de certains camps plus que d'autres.

Les orientations attribuées aux médias sont des **caractérisations indicatives et simplifiées**, données par souci de transparence. Elles ne constituent pas un jugement définitif sur la ligne éditoriale d'un média. La synthèse s'appuie d'ailleurs sur le contenu réel des articles, et pas seulement sur ces étiquettes.
