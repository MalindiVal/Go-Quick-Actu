# Go-Quick-Actu

API REST en Go qui **agrège l'actualité française** depuis des médias, des annonces officielles, des réseaux sociaux et des déclarations de partis politiques, **analyse chaque contenu avec une IA locale** et produit des **synthèses multi-sources** : les faits communs, puis la façon dont chaque source traite l'information.

## Fonctionnalités

- **Agrégation RSS/Atom** de sources de cinq types (`type` dans l'API). La liste fait foi dans [`internal/sources/sources.json`](internal/sources/sources.json) : la page `/sources` du front et `GET /sources` la reprennent telle quelle, avec le nombre de sources, sans autre fichier à mettre à jour.
  - `media` : médias généralistes nationaux et régionaux, chacun avec une orientation éditoriale indicative. Le Point, Le Parisien et Sud Ouest n'y figurent pas : leur flux refuse les lecteurs automatiques, n'a pas de dates ou ne répond pas. Certains médias sont marqués :
    - `"investigative": true` pour la **presse d'investigation**, nationale et locale. L'Informé et Arrêt sur images n'y figurent pas : pas de flux RSS exploitable ;
    - `specialty` pour la **presse spécialisée**, avec son type d'actualité (Gaming, Économie, Sport, Cinéma…). Les Échos, Capital, Voici, Gala et Purepeople n'y figurent pas : leur flux RSS est introuvable ou refuse les lecteurs automatiques ;
    - `"video": true` pour les chaînes YouTube et `"factcheck": true` pour les rubriques de vérification (voir plus bas).
  - `official` : communiqués d'institutions (Parlement, Conseil constitutionnel, ministères, INSEE) ;
  - `ngo` : associations et ONG (droits humains, aide humanitaire et sociale, environnement, protection animale, lutte contre la corruption, libertés numériques), qui apportent constats de terrain et rapports mais défendent une cause. Comme pour les partis, l'IA leur attribue leurs affirmations (« selon telle association… ») au lieu de les présenter comme des faits ;
  - `social` : hashtags Mastodon et communautés Lemmy, publications non vérifiées ;
  - `party` : déclarations publiées sur le site officiel des partis. Le RN, le PCF, Renaissance, Reconquête et Horizons n'y figurent pas : ils ne publient pas de flux RSS accessible.
- **Analyse IA** de chaque contenu : extraction de 10 mots-clés (personnes, lieux, organisations, puis thèmes), des **pays concernés** (0 à 3, le principal en premier) et classement dans **1 à 3 types d'actualité**, le principal en premier (une série adaptée d'un jeu vidéo est à la fois « Télévision » et « Gaming »). Les 15 types :
  - Politique, Économie, International, Société, Santé, Sciences & Tech, Environnement ;
  - Sport, Faits divers, Insolite ;
  - Divertissement, Gaming, Cinéma, Télévision, People.
- **Synthèse multi-sources** pour un mot-clé :
  - un résumé neutre des faits communs ;
  - pour chaque source, l'angle choisi, ce qui est mis en avant ou passé sous silence, et le vocabulaire employé. Le modèle sait qu'une annonce officielle reflète le point de vue de l'institution, qu'une publication sur un réseau social n'est pas vérifiée, et qu'une déclaration de parti est partisane : il l'attribue au parti au lieu de la présenter comme un fait.
- **Résumés de l'actualité** : éditions de **8h**, **12h** et **20h**, plus une édition **direct** (les 3 dernières heures). Chaque résumé regroupe les contenus par événement et garde les plus importants.
- **Synthèse par type** : les principaux événements d'un type au choix (Politique, Gaming…) sur une période. Un article compte pour chacun de ses types.
- **Classement par pays** : l'IA indique les pays où se passent les faits, ou que le contenu concerne directement (France, États-Unis, Royaume-Uni…), dans la même analyse que les mots-clés, sans appel supplémentaire. Ils sont gardés en codes ISO 3166-1 (`FR`, `US`, `GB`…) dans le champ `countries` des articles ; leurs noms en français viennent des données CLDR de `golang.org/x/text`, sans liste à tenir à jour. `GET /countries` donne les pays couverts sur la période et leur nombre de contenus, `GET /synthesis/country` les principaux événements d'un pays, comme la synthèse par type. Seuls les contenus analysés depuis l'ajout de cette fonction ont des pays : les plus anciens n'en ont pas.
- **Votes au Parlement** : les votes de l'Assemblée nationale et du Sénat sur l'ensemble des projets et propositions de loi, avec la position de chaque groupe politique (pour, contre, abstention, nombre de votants). Les votes sur les amendements, les articles et les parties d'un budget sont écartés.
  - Assemblée : [open data](https://data.assemblee-nationale.fr) des scrutins de la législature et des groupes, relu toutes les 6 heures seulement s'il a changé (`If-Modified-Since`).
  - Sénat : il ne publie ses scrutins qu'en pages web. L'API lit la liste des scrutins de chaque session, puis une seule fois la page de chaque vote sur une loi, avec une seconde de pause entre deux pages (son `robots.txt` les autorise).
  - Les votes des deux chambres sur une même loi sont rapprochés d'après son titre. Les votes de la session en cours et de la précédente sont gardés en mémoire.
  - `GET /votes` les donne, avec une recherche par mots du titre. Quand une synthèse porte sur un sujet dont le titre d'une loi contient le mot-clé, ses votes sont ajoutés à la réponse (`votes`) et donnés à l'IA comme des résultats officiels, qu'elle peut citer dans le résumé.
- **Définition des mots-clés** : une définition tirée de Wikipédia, avec son lien, et une catégorie choisie par l'IA (Personnalité, Lieu, Institution, Entreprise, Média, Équipe, Mouvement, Affaire, Événement, Loi, Fonction, Œuvre, Produit ou Thème). Après chaque agrégation, jusqu'à 40 mots-clés fréquents sont définis, pour 30 jours. Seuls les mots-clés sont envoyés à Wikipédia. Affichées dans les synthèses et les tendances (`definitions` dans `GET /synthesis` ; `category`, `definition` et `definition_url` dans `GET /trending`).
- **Synthèses gardées et réutilisées** : une synthèse déjà écrite est servie aussitôt et renouvelée en arrière-plan quand ses articles changent. Les résumés des 7 derniers jours sur le même sujet, ou tirés des mêmes articles, sont donnés à l'IA comme contexte de la suivante ; les articles priment.
- **Sujets tendances** : les mots-clés repris par au moins deux sources différentes sur la période (6 h à 7 jours), classés selon le nombre de sources, la hausse par rapport aux 7 jours précédents et la variété des types de source. Les noms propres passent devant les thèmes vagues, les mots-clés éparpillés dans tous les types d'actualité sont pénalisés, et les variantes d'un même sujet (« Lecornu », « Sébastien Lecornu ») sont regroupées. Chaque sujet est marqué *nouveau*, *en hausse* ou *installé*. Le calcul n'appelle pas l'IA.
- **Tendances hors presse** : les recherches qui montent sur Google en France (Google Trends) et, si une application Reddit est configurée, les publications les plus votées du jour sur r/france (ou d'autres communautés). Chaque tendance est rapprochée des articles des dernières 48 h : on voit si la presse en parle, et combien de sources, ou si le sujet circule sans être couvert. X (Twitter) et Facebook ne sont pas suivis : X réserve ses tendances à son API payante et Meta n'en publie aucune. Les tendances sont gardées 10 minutes en cache.
- **Degré d'importance** : dans les résumés et les synthèses par sujet, chaque événement reçoit un score de 0 à 100 et un niveau de 1 à 5 (Mineure, Secondaire, Notable, Importante, Majeure), relatifs aux autres événements. Le score combine le jugement éditorial du modèle (50 %), le nombre de sources qui en parlent (35 %) et la diversité de leurs types (15 %). Les événements sont triés du plus au moins important.
- **IA locale** : un modèle servi par [Ollama](https://ollama.com) (`qwen3.5:4b` par défaut). Aucune donnée ne sort de la machine, même si une clé API cloud est renseignée. Le repli vers Claude puis OpenAI ne s'active qu'avec `IA_FALLBACK=true`.
- **Images** : chaque article garde l'image fournie par son flux (enclosure, `media:content`, `media:thumbnail` ou première image de la description). Pour la presse dont le flux n'en a pas, l'image de partage de la page (`og:image`) est lue une fois, à l'arrivée de l'article. Les articles plus anciens reçoivent leur image aux agrégations suivantes, au plus 300 pages lues par passage, sans nouvel appel à l'IA. Le champ `image` est renvoyé avec les articles, et chaque événement des résumés reçoit l'image d'un de ses articles, de la presse en priorité. Le front affiche les images depuis le site du média, avec son nom en crédit. Libération et La Tribune n'en fournissent pas.
- **Logos des sources** : l'API lit le logo de chaque source sur son site (champ `site`) : l'icône déclarée pour les écrans d'accueil (`apple-touch-icon`), sinon la plus grande icône, sinon `/favicon.ico` ; pour une chaîne YouTube, son avatar. Les logos sont lus au démarrage, en arrière-plan (une trentaine de secondes), gardés une semaine en mémoire et servis par `GET /sources/logo`. Le front les affiche à côté du nom des sources, ou l'initiale de la source quand le site n'en fournit pas : Ouest-France, L'Équipe et le ministère de l'Économie refusent leurs pages et leurs icônes aux lecteurs automatiques.
- **Vidéos YouTube** : les chaînes d'information marquées `video` dans `sources.json` (HugoDécrypte, Brut, Arte, chaînes vidéo des grands médias…) sont lues par leur flux Atom public, sans clé d'API. Leurs vidéos passent par la même analyse IA que les articles (types, mots-clés) et comptent dans les tendances et les synthèses. Le front les affiche sur `/videos` et dans une section « En vidéo » des synthèses, avec un lecteur `youtube-nocookie` chargé seulement au clic.
- **Fact-checking** : les rubriques de vérification marquées `factcheck` dans `sources.json` sont suivies (Les Décodeurs du Monde, CheckNews de Libération, Les Surligneurs…). Chaque synthèse affiche une section « Vérifications des faits » avec leurs articles des 30 derniers jours sur le sujet. Avec une clé `FACTCHECK_API_KEY`, elle montre aussi les affirmations vérifiées par les fact-checkeurs francophones recensés par [Google Fact Check Tools](https://toolbox.google.com/factcheck/explorer), avec leur verdict (« Faux », « Trompeur »…) coloré selon son sens. Seul le sujet recherché est envoyé à Google. La page `/verifications` liste les dernières vérifications.
- **Notes des films, séries et jeux** : pour les articles Cinéma, Télévision et Gaming, l'IA repère l'œuvre dont parle l'article (un seul film, une seule série ou un seul jeu, avec son titre original s'il est connu). Ses notes sont ensuite cherchées :
  - films et séries : **IMDb**, **Metacritic** et Rotten Tomatoes via [OMDb](https://www.omdbapi.com) (`OMDB_API_KEY`) ;
  - jeux : **OpenCritic** via son API officielle sur RapidAPI (`OPENCRITIC_API_KEY`) et **Metacritic** via [RAWG](https://rawg.io/apidocs) (`RAWG_API_KEY`).

  Le titre doit correspondre exactement : « Dune » ne reçoit pas les notes de « Dune: Part Two ». Les notes sont gardées en base et rafraîchies tous les 3 jours pour les œuvres des 30 derniers jours, et 60 articles au plus sont examinés par agrégation. Elles sont renvoyées dans le champ `work` des articles et des événements des résumés. Le front les affiche en badges colorés : vert à partir de 75/100, jaune de 50 à 74, rouge en dessous. Chaque fournisseur ne s'active qu'avec sa clé, et sans aucune clé l'étape est sautée. Seuls les titres des œuvres sont envoyés à ces services.
- **Agrégation incrémentale** : les articles déjà analysés ne sont pas renvoyés à l'IA. Au plus 20 articles par flux et par passage (`MAX_ITEMS_PER_FEED`).

## Stack technique

| Domaine | Outil |
|---|---|
| Langage | Go 1.25 |
| Serveur HTTP | [Gin](https://github.com/gin-gonic/gin) |
| Lecture RSS | [gofeed](https://github.com/mmcdole/gofeed) |
| Base de données | PostgreSQL ([lib/pq](https://github.com/lib/pq)) |
| IA | [Ollama](https://ollama.com) (local), [SDK Anthropic](https://github.com/anthropics/anthropic-sdk-go) et [SDK OpenAI](https://github.com/openai/openai-go) (repli facultatif) |
| Front | [Next.js](https://nextjs.org) (App Router, TypeScript) |
| Automatisation | [n8n](https://n8n.io) |
| Déploiement | Docker, Docker Compose, GitHub Actions, GitHub Container Registry |

## Architecture

```
.
├── main.go              # Point d'entrée : charge .env, connecte la base, lance le serveur
├── routes/              # Déclaration des routes HTTP
├── controllers/         # Handlers HTTP (articles, sources, types, tendances, synthèse, résumés, auth)
├── articledao/          # Accès aux articles en base (lecture, écriture)
├── db/                  # Connexion PostgreSQL, création du schéma, schema.sql
├── ia/                  # Analyse, synthèse, résumés et importance (Ollama, repli Claude/OpenAI facultatif)
├── digest/              # Éditions de 8h, 12h, 20h et direct
├── rss/                 # Lecture des flux et conversion en articles
├── trending/           # Calcul des sujets tendances à partir des mots-clés
├── countries/          # Pays : codes ISO, noms en français, lecture des réponses de l'IA
├── parlement/          # Votes de l'Assemblée nationale et du Sénat sur les lois
├── ratings/            # Notes IMDb, Metacritic, OpenCritic des œuvres (OMDb, OpenCritic, RAWG)
├── socialtrends/       # Tendances hors presse (Google Trends, Reddit) et rapprochement avec la presse
├── internal/aicache/    # Textes écrits par l'IA, gardés en base
├── internal/background/ # Anciens résumés donnés en contexte aux nouveaux
├── internal/keywords/   # Définition (Wikipédia) et catégorie des mots-clés
├── internal/sources/    # Chargement et validation de la liste des sources
│   └── sources.json     # Liste des sources agrégées (source de vérité)
├── topics/              # Liste des types d'actualité (source de vérité)
├── models/              # Modèle Article
└── web/                 # Front Next.js (éditions, tendances, synthèses, types, pays, votes, sources)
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
| `/tendances?heures=…` | Sujets tendances sur 6 h, 24 h, 3 jours ou 7 jours, puis tendances Google et Reddit avec leur couverture par la presse. Les 10 premiers sujets figurent aussi sur la page d'accueil | `GET /trending`, `GET /trending/social` |
| `/videos?heures=…&chaine=…` | Dernières vidéos des chaînes YouTube sur 24 h, 48 h ou 7 jours, filtrables par chaîne | `GET /videos` |
| `/verifications?heures=…` | Derniers articles des rubriques de fact-checking sur 48 h, 7 jours ou 30 jours | `GET /factchecks` |
| `/synthese?keyword=…` | Faits communs, angle de chaque source, frise gauche–droite, couverture par type de source, angle mort | `GET /synthesis` |
| `/types`, `/types/<type>` | Principaux événements d'un type sur 24 h, 3 jours ou 7 jours | `GET /synthesis/topic` |
| `/pays`, `/pays/<code>` | Pays dont parle l'actualité des 7 derniers jours, puis principaux événements d'un pays sur 24 h, 3 jours ou 7 jours | `GET /countries`, `GET /synthesis/country` |
| `/votes?q=…` | Lois votées à l'Assemblée et au Sénat, avec la position de chaque groupe, recherche par titre. Les synthèses ont aussi une section « Au Parlement » quand une loi correspond au sujet | `GET /votes` |
| `/sources` | Les sources, leur type et leur orientation indicative | `GET /sources` |
| `/admin` | Bouton « Mettre à jour les articles ». La clé `ADMIN_API_KEY` est demandée une fois, puis gardée 8 h dans un cookie httpOnly | `POST /aggregate` |

Chaque page (`web/app/**/page.tsx`) lit seulement les paramètres de l'URL, puis rend une vue de [`web/components/views/`](web/components/views). La vue charge ses données dans le navigateur avec les hooks de [`web/hooks/`](web/hooks) (`useDigest`, `useSynthesis`, `useTrending`, `useVideos`, `useFactChecks`…, construits sur `useApi`) et affiche des emplacements gris pendant le chargement. Une synthèse générée par le modèle peut prendre une à deux minutes sur processeur.

Les hooks passent par le proxy de Next `/api/<route>` ([`web/app/api/[...path]/route.ts`](web/app/api/%5B...path%5D/route.ts)) : le navigateur ne parle qu'à Next.js, qui appelle l'API à l'adresse `API_URL`. L'API n'a donc pas besoin de CORS. Le proxy relaie seulement les routes `GET` de l'API et garde les réponses en cache (synthèses 15 min, éditions et tendances 5 min, direct 1 min) pour ne pas relancer le modèle à chaque visite. L'agrégation n'y passe pas : la page `/admin` la lance par une Server Action. Sur l'édition direct, la page d'accueil relit le résumé chaque minute et propose d'afficher la nouvelle version.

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
- Facultatif : une clé API [Anthropic](https://console.anthropic.com/) ou [OpenAI](https://platform.openai.com/), pour le repli (`IA_FALLBACK=true`)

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
| `IA_FALLBACK` | `true` : repli vers Claude puis OpenAI si le modèle principal échoue. Par défaut, seule l'IA locale est utilisée | `false` |
| `ANTHROPIC_API_KEY` | Clé API Claude, pour le repli (ou en principal) | facultative |
| `OPENAI_API_KEY` | Clé API OpenAI, dernier repli | facultative |
| `MAX_ITEMS_PER_FEED` | Articles pris au plus par flux et par agrégation | `20` |
| `ADMIN_API_KEY` | Clé qui protège `POST /aggregate` (en-tête `X-API-Key`) | sans elle, la route est désactivée |
| `OMDB_API_KEY` | Notes IMDb, Metacritic et Rotten Tomatoes des films et séries ([clé gratuite](https://www.omdbapi.com/apikey.aspx)) | sans elle, pas de notes de films |
| `OPENCRITIC_API_KEY` | Notes OpenCritic des jeux (API officielle sur RapidAPI) | sans elle, pas de note OpenCritic |
| `RAWG_API_KEY` | Notes Metacritic des jeux ([clé gratuite](https://rawg.io/apidocs)) | sans elle, pas de note Metacritic des jeux |
| `FACTCHECK_API_KEY` | Verdicts des fact-checkeurs dans les synthèses ([clé d'API Google Cloud gratuite](https://developers.google.com/fact-check/tools/api), API « Fact Check Tools » activée) | sans elle, seuls les articles des sources de fact-checking sont affichés |
| `SOURCES_FILE` | Fichier JSON des sources qui remplace la liste intégrée au binaire (Docker Compose y monte `internal/sources/sources.json`) | la liste `internal/sources/sources.json` intégrée à la compilation |
| `REDDIT_CLIENT_ID`, `REDDIT_CLIENT_SECRET` | Application Reddit gratuite de type « script » ([reddit.com/prefs/apps](https://www.reddit.com/prefs/apps)), pour les tendances Reddit | sans elles, Reddit n'est pas suivi |
| `REDDIT_SUBREDDITS` | Communautés suivies, séparées par des virgules | `france` |
| `REDDIT_USER_AGENT` | User-Agent envoyé à Reddit, idéalement avec votre pseudo | `server:goquickactu:1.0` |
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
| `GET` | `/sources/logo?name=…` | Logo d'une source (PNG, JPEG, ICO…), 404 si son site n'en fournit pas |
| `GET` | `/topics` | Liste les types d'actualité |
| `GET` | `/trending?hours=…&limit=…` | Sujets tendances (`hours` de 1 à 168, 24 par défaut) |
| `GET` | `/trending/social` | Tendances Google Trends et Reddit, avec leur couverture par la presse |
| `GET` | `/videos` | Dernières vidéos des chaînes YouTube (`hours` 1–168, défaut 48 ; `limit` 1–60, défaut 24) |
| `GET` | `/factchecks` | Vérifications des faits : articles des sources `factcheck` et, avec `keyword` et `FACTCHECK_API_KEY`, verdicts Google Fact Check (`keyword` : sujet, cherché sur 30 jours ; sinon `hours` 1–720, défaut 168 ; `limit` 1–60, défaut 20) |
| `GET` | `/synthesis?keyword=…&limit=…` | Synthèse multi-sources pour un mot-clé |
| `GET` | `/synthesis/topic?topic=…&hours=…&min_level=…` | Principaux événements d'un type |
| `GET` | `/countries?hours=…` | Pays dont parlent les contenus de la période (`hours` 1–168, défaut 168), avec leur nombre de contenus |
| `GET` | `/synthesis/country?country=…&hours=…&min_level=…` | Principaux événements d'un pays (`country` : code ISO, `FR`, `US`, `GB`…) |
| `GET` | `/votes?q=…&limit=…` | Lois votées à l'Assemblée et au Sénat, avec le vote de chaque groupe (`limit` 1–200, défaut 30). 503 tant que le premier chargement, d'environ deux minutes, n'est pas fini |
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

### Changement de la liste des sources

Les sources sont dans [`internal/sources/sources.json`](internal/sources/sources.json) :

```json
{
  "sources": [
    {
      "name": "Le Monde",
      "type": "media",
      "url": "https://www.lemonde.fr/rss/une.xml",
      "political_leaning": "Centre gauche"
    }
  ]
}
```

| Champ | Obligatoire | Valeur |
|---|---|---|
| `name` | oui | nom affiché, unique |
| `type` | oui | `media`, `official`, `social`, `party` ou `ngo` |
| `url` | oui | flux RSS/Atom en `http(s)`, unique. Chaîne YouTube : `https://www.youtube.com/feeds/videos.xml?channel_id=UC…` |
| `site` | non | page d'accueil de la source, où son logo est cherché. Par défaut : la chaîne pour un flux YouTube, sinon l'adresse du serveur du flux. À indiquer quand le flux est servi par un autre serveur (L'Équipe, Blast) |
| `political_leaning` | non | orientation affichée à côté de la source |
| `specialty` | non | presse spécialisée : un des types d'actualité (`GET /topics`) |
| `investigative` | non | `true` pour la presse d'investigation |
| `video` | non | `true` pour une chaîne YouTube (page `/videos`) |
| `factcheck` | non | `true` pour une rubrique ou un média de vérification des faits (page `/verifications`) |

Le fichier est vérifié au démarrage : un champ mal orthographié, un type inconnu ou un doublon arrête l'API avec la raison. Avec Docker Compose, il est monté dans le conteneur : `docker compose restart app` suffit pour prendre en compte une modification. Sans Docker, relancer l'API, ou donner un autre fichier avec `SOURCES_FILE`. Une source retirée du fichier n'est plus lue, mais ses articles déjà enregistrés restent.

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
