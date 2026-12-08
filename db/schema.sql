-- Script de création de la base de données PostgreSQL pour Go-Quick-Actu.
-- L'application crée ce schéma et met à jour la table "sources"
-- automatiquement au démarrage (voir db/postgres.go), ce script sert pour
-- une mise en place manuelle (psql, outil d'admin, conteneur d'init, etc.).

-- À exécuter en tant que superutilisateur / rôle disposant du droit CREATEDB,
-- connecté à une base par défaut (ex: postgres), PAS à "quickactu" elle-même.
CREATE DATABASE quickactu;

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

-- Données de référence : sources agrégées par l'application.
-- (Doit rester aligné avec sources/sources.go, seule source de vérité ;
-- l'application les réinjecte de toute façon à chaque démarrage.)
INSERT INTO sources (name, url, kind, political_leaning) VALUES
    ('France Info', 'https://www.franceinfo.fr/france.rss', 'media', 'Service public - ligne éditoriale neutre'),
    ('Le Figaro', 'https://www.lefigaro.fr/rss/figaro_actualites.xml', 'media', 'Droite'),
    ('Le Monde', 'https://www.lemonde.fr/rss/une.xml', 'media', 'Centre gauche'),
    ('Libération', 'https://www.liberation.fr/arc/outboundfeeds/rss/?outputType=xml', 'media', 'Gauche'),
    ('20 Minutes', 'https://www.20minutes.fr/feeds/rss-une.xml', 'media', 'Généraliste - ligne éditoriale peu marquée'),
    ('L''Express', 'https://www.lexpress.fr/arc/outboundfeeds/rss/alaune.xml', 'media', 'Centre droit'),
    ('BFM TV', 'https://www.bfmtv.com/rss/news-24-7/', 'media', 'Généraliste - ligne éditoriale souvent qualifiée de centre droit'),
    ('France 24', 'https://www.france24.com/fr/rss', 'media', 'Service public - ligne éditoriale neutre'),
    ('RFI', 'https://www.rfi.fr/fr/rss', 'media', 'Service public - ligne éditoriale neutre'),
    ('Ouest-France', 'https://www.ouest-france.fr/rss-en-continu.xml', 'media', 'Centre - presse régionale, ligne modérée'),
    ('Assemblée nationale', 'https://www.assemblee-nationale.fr/dyn/rss/communiques-de-presse.xml', 'official', 'Institutionnel - communication officielle'),
    ('Sénat', 'https://www.senat.fr/rss/presse.rss', 'official', 'Institutionnel - communication officielle'),
    ('Conseil constitutionnel', 'https://www.conseil-constitutionnel.fr/flux/rss.xml', 'official', 'Institutionnel - communication officielle'),
    ('Ministère de l''Économie', 'https://www.economie.gouv.fr/rss/toutesactualites', 'official', 'Institutionnel - communication officielle'),
    ('Ministère de la Transition écologique', 'https://ecologie.gouv.fr/rss-presse.xml', 'official', 'Institutionnel - communication officielle'),
    ('INSEE', 'https://www.insee.fr/fr/flux/1', 'official', 'Institutionnel - statistique publique'),
    ('Mastodon #actualite', 'https://piaille.fr/tags/actualite.rss', 'social', 'Réseau social - publications d''utilisateurs, non vérifiées'),
    ('Mastodon #politique', 'https://piaille.fr/tags/politique.rss', 'social', 'Réseau social - publications d''utilisateurs, non vérifiées'),
    ('Lemmy c/france', 'https://jlai.lu/feeds/c/france.xml', 'social', 'Réseau social - publications d''utilisateurs, non vérifiées'),
    ('Lutte ouvrière', 'https://www.lutte-ouvriere.org/rss.xml', 'party', 'Extrême gauche'),
    ('La France insoumise', 'https://lafranceinsoumise.fr/category/communiques/feed/', 'party', 'Gauche radicale'),
    ('Parti socialiste', 'https://www.parti-socialiste.fr/feed', 'party', 'Gauche - social-démocratie'),
    ('Les Écologistes', 'https://lesecologistes.fr/rss.xml', 'party', 'Gauche - écologie politique'),
    ('MoDem', 'https://www.mouvementdemocrate.fr/rss.xml', 'party', 'Centre'),
    ('Les Républicains', 'https://republicains.fr/feed/', 'party', 'Droite'),
    ('Debout la France', 'https://www.debout-la-france.fr/feed', 'party', 'Droite souverainiste')
ON CONFLICT (name) DO UPDATE SET
    url               = EXCLUDED.url,
    kind              = EXCLUDED.kind,
    political_leaning = EXCLUDED.political_leaning;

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
