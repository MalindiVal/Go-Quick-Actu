-- Script de création de la base de données PostgreSQL pour Go-Quick-Actu.
-- L'application crée ce schéma et met à jour la table "sources"
-- automatiquement au démarrage (voir db/schema.go), ce script sert pour
-- une mise en place manuelle (psql, outil d'admin, conteneur d'init, etc.).

-- À exécuter en tant que superutilisateur / rôle disposant du droit CREATEDB,
-- connecté à une base par défaut (ex: postgres), PAS à "quickactu" elle-même.
CREATE DATABASE IF NOT EXISTS quickactu;

-- Se connecter ensuite à la base nouvellement créée avant de lancer la suite :
--   \c quickactu

-- Sources agrégées (flux RSS/Atom), avec leur type (media, official,
-- social, party) et leur orientation politique indicative (caractérisation
-- simplifiée, à but de transparence).
CREATE TABLE IF NOT EXISTS sources (
    id                SERIAL PRIMARY KEY,
    name              TEXT NOT NULL UNIQUE,
    url               TEXT NOT NULL UNIQUE,
    kind              TEXT NOT NULL DEFAULT 'media',
    political_leaning TEXT
);

-- Bases créées avant l'ajout du type de source.
ALTER TABLE sources ADD COLUMN IF NOT EXISTS kind TEXT NOT NULL DEFAULT 'media';

-- Résumés de l'actualité (éditions de 8h, 12h et 20h), stockés une fois
-- générés. L'édition "direct" est calculée à la demande, sans stockage.
CREATE TABLE IF NOT EXISTS digests (
    edition      TEXT NOT NULL,
    edition_date DATE NOT NULL,
    content      JSONB NOT NULL,
    generated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (edition, edition_date)
);

-- Mots-clés extraits des articles par l'IA, dédupliqués.
CREATE TABLE IF NOT EXISTS keywords (
    id   SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

-- Types d'actualité (taxonomie fixe), utilisés pour classer les articles.
-- Un article peut en avoir plusieurs (table article_topics).
CREATE TABLE IF NOT EXISTS topics (
    id   SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS articles (
    id           SERIAL PRIMARY KEY,
    title        TEXT NOT NULL,
    link         TEXT NOT NULL UNIQUE,
    description  TEXT,
    source_id    INTEGER REFERENCES sources(id),
    topic_id     INTEGER REFERENCES topics(id), -- obsolète, remplacé par article_topics
    published_at TIMESTAMPTZ,
    -- Version de la taxonomie sous laquelle l'article a été analysé
    -- (voir topics.Version) : un article plus ancien est réanalysé.
    taxonomy_version INTEGER NOT NULL DEFAULT 0
);

-- Bases créées avant ces colonnes.
ALTER TABLE articles ADD COLUMN IF NOT EXISTS taxonomy_version INTEGER NOT NULL DEFAULT 0;

-- Types d'un article (1 à 3). position 0 = type principal.
CREATE TABLE IF NOT EXISTS article_topics (
    article_id INTEGER NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
    topic_id   INTEGER NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
    position   SMALLINT NOT NULL DEFAULT 0,
    PRIMARY KEY (article_id, topic_id)
);

INSERT INTO article_topics (article_id, topic_id, position)
SELECT id, topic_id, 0
FROM articles
WHERE topic_id IS NOT NULL
ON CONFLICT DO NOTHING;

UPDATE articles
SET topic_id = NULL
WHERE topic_id IS NOT NULL;

-- Association many-to-many entre articles et mots-clés.
CREATE TABLE IF NOT EXISTS article_keywords (
    article_id INTEGER NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
    keyword_id INTEGER NOT NULL REFERENCES keywords(id) ON DELETE CASCADE,
    PRIMARY KEY (article_id, keyword_id)
);

-- Tri par date de publication (utilisé par GET /articles).
CREATE INDEX IF NOT EXISTS idx_articles_published_at ON articles (published_at DESC);

-- Filtrage par source.
CREATE INDEX IF NOT EXISTS idx_articles_source_id ON articles (source_id);

-- Filtrage par type.
CREATE INDEX IF NOT EXISTS idx_articles_topic_id ON articles (topic_id);
CREATE INDEX IF NOT EXISTS idx_article_topics_topic_id ON article_topics (topic_id);

-- Les sources ne sont pas listées ici : internal/sources/sources.json fait foi, et
-- l'application les insère et les met à jour à chaque démarrage.

-- Données de référence : types d'actualité.
-- (Doit rester aligné avec topics/topics.go, seule source de vérité ;
-- l'application les réinjecte de toute façon à chaque démarrage, et
-- supprime les types retirés.)
INSERT INTO topics (name) VALUES
    ('Politique'),
    ('Économie'),
    ('International'),
    ('Société'),
    ('Santé'),
    ('Sciences & Tech'),
    ('Environnement'),
    ('Sport'),
    ('Faits divers'),
    ('Insolite'),
    ('Divertissement'),
    ('Gaming'),
    ('Cinéma'),
    ('Télévision'),
    ('People')
ON CONFLICT (name) DO NOTHING;

ALTER TABLE articles
ADD COLUMN IF NOT EXISTS image_url TEXT;

CREATE TABLE IF NOT EXISTS article_works (
    article_id INTEGER PRIMARY KEY
        REFERENCES articles(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    original_title TEXT NOT NULL DEFAULT '',
    title_key TEXT NOT NULL DEFAULT '',
    year INTEGER NOT NULL DEFAULT 0,
    checked_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS work_ratings (
    kind TEXT NOT NULL,
    title_key TEXT NOT NULL,
    year INTEGER NOT NULL DEFAULT 0,
    ratings JSONB NOT NULL DEFAULT '[]',
    fetched_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (kind, title_key, year)
);

CREATE TABLE IF NOT EXISTS article_countries (
    article_id INTEGER NOT NULL
        REFERENCES articles(id) ON DELETE CASCADE,
    country CHAR(2) NOT NULL,
    position SMALLINT NOT NULL DEFAULT 0,
    PRIMARY KEY (article_id, country)
);

CREATE INDEX IF NOT EXISTS idx_article_countries_country
ON article_countries (country);

-- Synthèses écrites par l'IA, gardées pour être servies sans attendre
-- (voir internal/aicache). fingerprint identifie les articles utilisés.
CREATE TABLE IF NOT EXISTS ai_cache (
    key          TEXT PRIMARY KEY,
    fingerprint  TEXT NOT NULL,
    content      JSONB NOT NULL,
    generated_at TIMESTAMPTZ NOT NULL
);

-- Définition et catégorie (Personnalité, Lieu, Affaire, Mouvement, Produit,
-- Événement) des mots-clés, par mot-clé en minuscules (voir
-- internal/keywords). Vides si rien ne convient.
CREATE TABLE IF NOT EXISTS keyword_definitions (
    key        TEXT PRIMARY KEY,
    category   TEXT NOT NULL DEFAULT '',
    definition TEXT NOT NULL DEFAULT '',
    url        TEXT NOT NULL DEFAULT '', -- page Wikipédia de la définition
    defined_at TIMESTAMPTZ NOT NULL
);
