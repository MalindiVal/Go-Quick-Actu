# Go-Quick-Actu

API REST en Go qui **agrège l'actualité française** depuis des médias, des annonces officielles, des réseaux sociaux et des déclarations de partis politiques, **analyse chaque contenu avec une IA locale** et produit des **synthèses multi-sources** : les faits communs, puis la façon dont chaque source traite l'information.

## Fonctionnalités

- **Agrégation RSS/Atom** de 47 sources de quatre types (`type` dans l'API) :
  - `media` : France Info, Le Figaro, Le Monde, Libération, 20 Minutes, L'Express, BFM TV, France 24, RFI et Ouest-France, chacun avec une orientation éditoriale indicative ;
  - `media` aussi, la **presse spécialisée**, avec son type d'actualité dans `specialty` :
    - Gaming : Jeuxvideo.com, Gamekult ;
    - Économie : La Tribune, Challenges, Alternatives Économiques ;
    - People : Public, Closer ;
    - Sport : L'Équipe, RMC Sport ;
    - Sciences & Tech : Numerama, 01net, Sciences et Avenir ;
    - Santé : Le Quotidien du Médecin ;
    - Environnement : Reporterre, Novethic ;
    - International : Courrier international ;
    - Faits divers : Actu17 ;
    - Cinéma : AlloCiné, Écran Large ;
    - Télévision : Télé-Loisirs ;
    - Divertissement : Konbini.

    Les Échos, Capital, Voici, Gala et Purepeople n'y figurent pas : leur flux RSS est introuvable ou refuse les lecteurs automatiques.
  - `official` : communiqués de l'Assemblée nationale et du Sénat, Conseil constitutionnel, ministères de l'Économie et de la Transition écologique, INSEE ;
  - `social` : hashtags #actualite et #politique sur Mastodon (piaille.fr), communauté c/france sur Lemmy (jlai.lu) ;
  - `party` : déclarations publiées sur le site officiel de Lutte ouvrière, La France insoumise, du Parti socialiste, des Écologistes, du MoDem, des Républicains et de Debout la France. Le RN, le PCF, Renaissance, Reconquête et Horizons n'y figurent pas : ils ne publient pas de flux RSS accessible.
- **Analyse IA** de chaque contenu : extraction de 5 mots-clés et classement dans **1 à 3 types d'actualité**, le principal en premier (une série adaptée d'un jeu vidéo est à la fois « Télévision » et « Gaming »). Les 15 types :
  - Politique, Économie, International, Société, Santé, Sciences & Tech, Environnement ;
  - Sport, Faits divers, Insolite ;
  - Divertissement, Gaming, Cinéma, Télévision, People.
- **Synthèse multi-sources** pour un mot-clé :
  - un résumé neutre des faits communs ;
  - pour chaque source, l'angle choisi, ce qui est mis en avant ou passé sous silence, et le vocabulaire employé. Le modèle sait qu'une annonce officielle reflète le point de vue de l'institution, qu'une publication sur un réseau social n'est pas vérifiée, et qu'une déclaration de parti est partisane : il l'attribue au parti au lieu de la présenter comme un fait.
- **Résumés de l'actualité** : éditions de **8h**, **12h** et **20h**, plus une édition **direct** (les 3 dernières heures). Chaque résumé regroupe les contenus par événement et garde les plus importants.
- **Synthèse par type** : les principaux événements d'un type au choix (Politique, Gaming…) sur une période. Un article compte pour chacun de ses types.
- **Degré d'importance** : dans les résumés et les synthèses par sujet, chaque événement reçoit un score de 0 à 100 et un niveau de 1 à 5 (Mineure, Secondaire, Notable, Importante, Majeure), relatifs aux autres événements. Le score combine le jugement éditorial du modèle (50 %), le nombre de sources qui en parlent (35 %) et la diversité de leurs types (15 %). Les événements sont triés du plus au moins important.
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
| Front | [Next.js](https://nextjs.org) (App Router, TypeScript) |
| Automatisation | [n8n](https://n8n.io) |
| Déploiement | Docker, Docker Compose, GitHub Actions, GitHub Container Registry |

## Architecture

```
.
├── main.go              # Point d'entrée : charge .env, connecte la base, lance le serveur
├── routes/              # Déclaration des routes HTTP
├── controllers/         # Handlers HTTP (articles, sources, types, synthèse, résumés, auth)
├── articledao/          # Accès aux articles en base (lecture, écriture)
├── db/                  # Connexion PostgreSQL, création du schéma, schema.sql
├── ia/                  # Analyse, synthèse, résumés et importance (Ollama, repli Claude/OpenAI)
├── digest/              # Éditions de 8h, 12h, 20h et direct
├── rss/                 # Lecture des flux et conversion en articles
├── sources/             # Liste des sources agrégées et leur type (source de vérité)
├── topics/              # Liste des types d'actualité (source de vérité)
├── models/              # Modèle Article
└── web/                 # Front Next.js (éditions, synthèses, types, sources)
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

## Front web

Le dossier [`web/`](web) contient le site, en Next.js. La pile Docker Compose le sert sur `http://localhost:3000`.

| Page | Contenu | API appelée |
|---|---|---|
| `/` | Éditions de 8h, 12h, 20h et direct. Les événements sont mis en page selon leur importance | `GET /digest` |
| `/synthese?keyword=…` | Faits communs, angle de chaque source, frise gauche–droite, couverture par type de source, angle mort | `GET /synthesis` |
| `/types`, `/types/<type>` | Principaux événements d'un type sur 24 h, 3 jours ou 7 jours | `GET /synthesis/topic` |
| `/sources` | Les sources, leur type et leur orientation indicative | `GET /sources` |
| `/admin` | Bouton « Mettre à jour les articles ». La clé `ADMIN_API_KEY` est demandée une fois, puis gardée 8 h dans un cookie httpOnly | `POST /aggregate` |

Les pages sont rendues côté serveur : le navigateur ne parle qu'à Next.js, qui appelle l'API à l'adresse `API_URL`. L'API n'a donc pas besoin de CORS. Les réponses sont gardées en cache (synthèses 15 min, éditions 5 min, direct 1 min) pour ne pas relancer le modèle à chaque visite.

En développement :

```bash
cd web
cp .env.example .env.local   # API_URL=http://localhost:8080
npm install
npm run dev                  # http://localhost:3000
```

## Automatisation avec n8n

La pile Docker Compose inclut [n8n](https://n8n.io), sur `http://localhost:5678`. À chaque `docker compose up`, les workflows de [`n8n/workflows/`](n8n/workflows) absents de n8n sont importés et activés :

| Workflow | Rôle |
|---|---|
| **Agrégation planifiée** | Toutes les 2 heures, appelle `POST /aggregate`. Une réponse `409` (agrégation déjà en cours) est normale. Toute autre erreur (clé invalide, API arrêtée…) fait échouer l'exécution, visible dans l'historique de n8n. |
| **Éditions de 8h, 12h et 20h** | À 8h, 12h et 20h (heure de Paris), appelle `POST /digest` pour générer et enregistrer l'édition. |
| **Synthèse à la demande** | Webhook `GET http://localhost:5678/webhook/synthese?keyword=climat&limit=8`, qui relaie `GET /synthesis`. Pratique pour brancher d'autres automatisations (e-mail, Slack, Telegram…). |

Mise en route :

1. Renseigne `ADMIN_API_KEY` dans `.env` : n8n s'en sert pour appeler `/aggregate` et `/digest`.
2. Ouvre `http://localhost:5678` et crée le compte propriétaire.

Un workflow déjà présent dans n8n n'est jamais réimporté, pour garder tes modifications faites dans l'interface. Pour repartir de la version du dépôt, supprime-le dans n8n puis relance `docker compose up -d`. La fréquence de l'agrégation se règle dans le nœud « Toutes les 2 heures ».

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
| `GET` | `/topics` | Liste les types d'actualité |
| `GET` | `/synthesis?keyword=…&limit=…` | Synthèse multi-sources pour un mot-clé |
| `GET` | `/synthesis/topic?topic=…&hours=…&min_level=…` | Principaux événements d'un type |
| `GET` | `/digest?edition=…&date=…&min_level=…` | Résumé de l'actualité : `8h`, `12h`, `20h` ou `direct` |
| `POST` | `/digest?edition=…&date=…` | (Re)génère une édition (protégée par clé) |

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

- `keyword` est obligatoire. La recherche ne tient pas compte des majuscules et trouve aussi les mots-clés qui le contiennent : `présidentiel` trouve « Présidentielle 2027 ».
- Si une seule source traite le sujet, la réponse contient un champ `warning` : la synthèse ne permet alors pas de comparer les points de vue.
- `limit` est facultatif : 8 par défaut, 20 au maximum.

Exemple de réponse :

```json
{
  "keyword": "climat",
  "articles_used": [ { "title": "…", "source": "Le Monde", "source_type": "media", "topics": ["Environnement", "Politique"], "keywords": ["…"] } ],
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

### Synthèse par type

```bash
curl "http://localhost:8080/synthesis/topic?topic=economie&hours=24&min_level=3"
```

- `topic` est obligatoire, parmi les types de `GET /topics`. Les majuscules et les accents sont ignorés (`cinema` trouve « Cinéma »).
- `hours` : période couverte, 24 h par défaut, 7 jours au maximum.
- `min_level` : ne garde que les événements de ce niveau d'importance ou plus (1 à 5, 1 par défaut).

### Résumés de l'actualité

```bash
curl "http://localhost:8080/digest?edition=20h"
curl "http://localhost:8080/digest?edition=direct&min_level=4"
curl "http://localhost:8080/digest?edition=8h&date=2026-12-01"
```

| Édition | Période couverte |
|---|---|
| `8h` | De 20h la veille à 8h |
| `12h` | De 8h à 12h |
| `20h` | De 12h à 20h |
| `direct` | Les 3 dernières heures, recalculé au plus toutes les 10 minutes |

Une édition de 8h, 12h ou 20h est enregistrée une fois générée, par n8n à l'heure dite ou à la première demande après cette heure. Avant cette heure, la réponse est `404`. `date` (AAAA-MM-JJ) vaut aujourd'hui par défaut.

Exemple de réponse :

```json
{
  "edition": "20h",
  "date": "2026-12-02",
  "articles_count": 60,
  "overview": "Aperçu en 2 phrases…",
  "stories": [
    {
      "title": "Campagne présidentielle 2027 : tensions et stratégies",
      "topics": ["Politique"],
      "importance": {
        "rank": 1, "level": 5, "label": "Majeure", "score": 89,
        "model_rating": 5, "source_count": 3, "source_kinds": 1
      },
      "summary": "…",
      "sources": [ { "name": "Le Monde", "type": "media", "political_leaning": "Centre gauche" } ],
      "articles": [ { "title": "…", "link": "https://…", "source": "Le Monde" } ]
    }
  ]
}
```

La génération prend plusieurs minutes avec l'IA locale (environ 3 minutes pour 20 articles sur un GPU intégré).

### Changement de la liste des types

Les types sont définis dans [`topics/topics.go`](topics/topics.go). Après une modification, augmente `topics.Version` : à la prochaine agrégation, les articles encore présents dans les flux sont réanalysés avec la nouvelle liste. Au démarrage, l'application ajoute les nouveaux types en base et supprime les types retirés.

## CI/CD

Le workflow [`.github/workflows/deploy.yml`](.github/workflows/deploy.yml) :

- **à chaque push et pull request sur `main`** : vérifie le formatage (`gofmt`), lance `go vet` et compile le projet ;
- **à chaque push sur `main`** : construit l'image Docker et la publie sur GitHub Container Registry, avec les tags `latest` et `sha-<commit>`.

## À propos des orientations politiques

Pour les annonces officielles et les réseaux sociaux, l'orientation indique la nature de la source plutôt qu'une position politique. Pour les partis, elle reprend leur positionnement couramment admis.

Les partis présents ne représentent pas tout l'échiquier : plusieurs partis majeurs, dont le RN et Renaissance, manquent faute de flux accessible. Une synthèse peut donc refléter les positions de certains camps plus que d'autres.

Les orientations attribuées aux médias sont des **caractérisations indicatives et simplifiées**, données par souci de transparence. Elles ne constituent pas un jugement définitif sur la ligne éditoriale d'un média. La synthèse s'appuie d'ailleurs sur le contenu réel des articles, et pas seulement sur ces étiquettes.
