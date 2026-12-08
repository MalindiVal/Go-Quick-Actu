// Package sources is the single source of truth for the RSS/Atom feeds the
// application aggregates. It is imported both by the controllers (to fetch
// feeds and expose them over the API) and by the db package (to seed the
// "sources" table), so the two never drift apart.
package sources

// Kind tells what sort of outlet a source is, because a press article, an
// official communiqué and a social media post are not read the same way.
type Kind string

const (
	// KindMedia is a news outlet with an editorial team.
	KindMedia Kind = "media"
	// KindOfficial is an institution speaking for itself (parliament,
	// ministry, statistics office...): primary source, but its own framing.
	KindOfficial Kind = "official"
	// KindSocial is user-generated content from a social network: close to
	// public opinion, but unverified.
	KindSocial Kind = "social"
	// KindParty is a political party's own statements: first-hand position
	// of the party, partisan by nature.
	KindParty Kind = "party"
)

// Labels used as PoliticalLeaning for non-media sources, where a
// left/right characterization would not make sense.
const (
	officialLeaning = "Institutionnel - communication officielle"
	socialLeaning   = "Réseau social - publications d'utilisateurs, non vérifiées"
)

// Source describes one RSS/Atom feed used for aggregation, its kind, and
// a commonly cited characterization of its editorial/political leaning.
//
// These labels are indicative simplifications of a much more nuanced
// reality (ownership, editorial line, and journalists' own views can all
// diverge), drawn from widely shared media-literacy characterizations of
// the French press landscape. They are provided for transparency so
// readers can factor source leaning into how they read an article, not as
// an authoritative judgment.
type Source struct {
	Name             string `json:"name"`
	URL              string `json:"-"`
	Kind             Kind   `json:"type"`
	PoliticalLeaning string `json:"political_leaning"`
	// Specialty is the news type (one of topics.Topics) a specialized
	// outlet covers; empty for general-interest sources.
	Specialty string `json:"specialty,omitempty"`
}

// nonPolitical is the leaning label of specialized outlets whose subject
// (games, cinema, celebrities...) has no left/right editorial line.
const nonPolitical = "ligne non politique"

var FeedSources = []Source{
	{
		Name:             "France Info",
		Kind:             KindMedia,
		URL:              "https://www.franceinfo.fr/france.rss",
		PoliticalLeaning: "Service public - ligne éditoriale neutre",
	},
	{
		Name:             "Le Figaro",
		Kind:             KindMedia,
		URL:              "https://www.lefigaro.fr/rss/figaro_actualites.xml",
		PoliticalLeaning: "Droite",
	},
	{
		Name:             "Le Monde",
		Kind:             KindMedia,
		URL:              "https://www.lemonde.fr/rss/une.xml",
		PoliticalLeaning: "Centre gauche",
	},
	{
		Name:             "Libération",
		Kind:             KindMedia,
		URL:              "https://www.liberation.fr/arc/outboundfeeds/rss/?outputType=xml",
		PoliticalLeaning: "Gauche",
	},
	{
		Name:             "20 Minutes",
		Kind:             KindMedia,
		URL:              "https://www.20minutes.fr/feeds/rss-une.xml",
		PoliticalLeaning: "Généraliste - ligne éditoriale peu marquée",
	},
	{
		Name:             "L'Express",
		Kind:             KindMedia,
		URL:              "https://www.lexpress.fr/arc/outboundfeeds/rss/alaune.xml",
		PoliticalLeaning: "Centre droit",
	},
	{
		Name:             "BFM TV",
		Kind:             KindMedia,
		URL:              "https://www.bfmtv.com/rss/news-24-7/",
		PoliticalLeaning: "Généraliste - ligne éditoriale souvent qualifiée de centre droit",
	},
	{
		Name:             "France 24",
		Kind:             KindMedia,
		URL:              "https://www.france24.com/fr/rss",
		PoliticalLeaning: "Service public - ligne éditoriale neutre",
	},
	{
		Name:             "RFI",
		Kind:             KindMedia,
		URL:              "https://www.rfi.fr/fr/rss",
		PoliticalLeaning: "Service public - ligne éditoriale neutre",
	},
	{
		Name:             "Ouest-France",
		Kind:             KindMedia,
		URL:              "https://www.ouest-france.fr/rss-en-continu.xml",
		PoliticalLeaning: "Centre - presse régionale, ligne modérée",
	},

	// Presse spécialisée : un ou deux titres par type d'actualité, pour
	// couvrir ce que la presse généraliste traite peu (jeux vidéo,
	// économie, people, sport...). Specialty donne le type couvert.
	{
		Name:             "Jeuxvideo.com",
		Kind:             KindMedia,
		URL:              "https://www.jeuxvideo.com/rss/rss.xml",
		PoliticalLeaning: "Presse jeux vidéo - " + nonPolitical,
		Specialty:        "Gaming",
	},
	{
		Name:             "Gamekult",
		Kind:             KindMedia,
		URL:              "https://www.gamekult.com/feed.xml",
		PoliticalLeaning: "Presse jeux vidéo - " + nonPolitical,
		Specialty:        "Gaming",
	},
	{
		Name:             "La Tribune",
		Kind:             KindMedia,
		URL:              "https://www.latribune.fr/feed.xml",
		PoliticalLeaning: "Presse économique - libérale, centre droit",
		Specialty:        "Économie",
	},
	{
		Name:             "Challenges",
		Kind:             KindMedia,
		URL:              "https://www.challenges.fr/rss.xml",
		PoliticalLeaning: "Presse économique - centre, ligne sociale-libérale",
		Specialty:        "Économie",
	},
	{
		Name:             "Alternatives Économiques",
		Kind:             KindMedia,
		URL:              "https://www.alternatives-economiques.fr/rss.xml",
		PoliticalLeaning: "Presse économique - gauche, économie sociale",
		Specialty:        "Économie",
	},
	{
		Name:             "Public",
		Kind:             KindMedia,
		URL:              "https://www.public.fr/feed",
		PoliticalLeaning: "Presse people - " + nonPolitical,
		Specialty:        "People",
	},
	{
		Name:             "Closer",
		Kind:             KindMedia,
		URL:              "https://www.closermag.fr/rss",
		PoliticalLeaning: "Presse people - " + nonPolitical,
		Specialty:        "People",
	},
	{
		Name:             "L'Équipe",
		Kind:             KindMedia,
		URL:              "https://dwh.lequipe.fr/api/edito/rss?path=/",
		PoliticalLeaning: "Presse sportive - " + nonPolitical,
		Specialty:        "Sport",
	},
	{
		Name:             "RMC Sport",
		Kind:             KindMedia,
		URL:              "https://rmcsport.bfmtv.com/rss/fil-sport/",
		PoliticalLeaning: "Presse sportive - " + nonPolitical,
		Specialty:        "Sport",
	},
	{
		Name:             "Numerama",
		Kind:             KindMedia,
		URL:              "https://www.numerama.com/feed/",
		PoliticalLeaning: "Presse tech - " + nonPolitical,
		Specialty:        "Sciences & Tech",
	},
	{
		Name:             "01net",
		Kind:             KindMedia,
		URL:              "https://www.01net.com/actualites/feed/",
		PoliticalLeaning: "Presse tech - " + nonPolitical,
		Specialty:        "Sciences & Tech",
	},
	{
		Name:             "Sciences et Avenir",
		Kind:             KindMedia,
		URL:              "https://www.sciencesetavenir.fr/rss.xml",
		PoliticalLeaning: "Presse scientifique - " + nonPolitical,
		Specialty:        "Sciences & Tech",
	},
	{
		Name:             "Le Quotidien du Médecin",
		Kind:             KindMedia,
		URL:              "https://www.lequotidiendumedecin.fr/rss.xml",
		PoliticalLeaning: "Presse médicale professionnelle - " + nonPolitical,
		Specialty:        "Santé",
	},
	{
		Name:             "Reporterre",
		Kind:             KindMedia,
		URL:              "https://reporterre.net/spip.php?page=backend",
		PoliticalLeaning: "Presse écologiste - gauche",
		Specialty:        "Environnement",
	},
	{
		Name:             "Novethic",
		Kind:             KindMedia,
		URL:              "https://www.novethic.fr/feed",
		PoliticalLeaning: "Presse finance durable et RSE - " + nonPolitical,
		Specialty:        "Environnement",
	},
	{
		Name:             "Courrier international",
		Kind:             KindMedia,
		URL:              "https://www.courrierinternational.com/feed/all/rss.xml",
		PoliticalLeaning: "Revue de presse étrangère - centre gauche",
		Specialty:        "International",
	},
	{
		Name:             "Actu17",
		Kind:             KindMedia,
		URL:              "https://actu17.fr/feed/",
		PoliticalLeaning: "Faits divers et sécurité - proche des sources policières",
		Specialty:        "Faits divers",
	},
	{
		Name:             "AlloCiné",
		Kind:             KindMedia,
		URL:              "https://www.allocine.fr/rss/news-cine.xml",
		PoliticalLeaning: "Presse cinéma - " + nonPolitical,
		Specialty:        "Cinéma",
	},
	{
		Name:             "Écran Large",
		Kind:             KindMedia,
		URL:              "https://www.ecranlarge.com/rss",
		PoliticalLeaning: "Presse cinéma et séries - " + nonPolitical,
		Specialty:        "Cinéma",
	},
	{
		Name:             "Télé-Loisirs",
		Kind:             KindMedia,
		URL:              "https://www.programme-tv.net/rss/news.xml",
		PoliticalLeaning: "Presse télé - " + nonPolitical,
		Specialty:        "Télévision",
	},
	{
		Name:             "Konbini",
		Kind:             KindMedia,
		URL:              "https://www.konbini.com/fr/feed/",
		PoliticalLeaning: "Média pop culture - " + nonPolitical,
		Specialty:        "Divertissement",
	},

	// Annonces officielles : institutions qui publient leurs propres
	// communiqués, sans intermédiaire journalistique.
	{
		Name:             "Assemblée nationale",
		Kind:             KindOfficial,
		URL:              "https://www.assemblee-nationale.fr/dyn/rss/communiques-de-presse.xml",
		PoliticalLeaning: officialLeaning,
	},
	{
		Name:             "Sénat",
		Kind:             KindOfficial,
		URL:              "https://www.senat.fr/rss/presse.rss",
		PoliticalLeaning: officialLeaning,
	},
	{
		Name:             "Conseil constitutionnel",
		Kind:             KindOfficial,
		URL:              "https://www.conseil-constitutionnel.fr/flux/rss.xml",
		PoliticalLeaning: officialLeaning,
	},
	{
		Name:             "Ministère de l'Économie",
		Kind:             KindOfficial,
		URL:              "https://www.economie.gouv.fr/rss/toutesactualites",
		PoliticalLeaning: officialLeaning,
	},
	{
		Name:             "Ministère de la Transition écologique",
		Kind:             KindOfficial,
		URL:              "https://ecologie.gouv.fr/rss-presse.xml",
		PoliticalLeaning: officialLeaning,
	},
	{
		Name:             "INSEE",
		Kind:             KindOfficial,
		URL:              "https://www.insee.fr/fr/flux/1",
		PoliticalLeaning: "Institutionnel - statistique publique",
	},
	// Réseaux sociaux : flux publics d'instances francophones du fédivers
	// (Mastodon, Lemmy), qui exposent du RSS sans clé d'API.
	{
		Name:             "Mastodon #actualite",
		Kind:             KindSocial,
		URL:              "https://piaille.fr/tags/actualite.rss",
		PoliticalLeaning: socialLeaning,
	},
	{
		Name:             "Mastodon #politique",
		Kind:             KindSocial,
		URL:              "https://piaille.fr/tags/politique.rss",
		PoliticalLeaning: socialLeaning,
	},
	{
		Name:             "Lemmy c/france",
		Kind:             KindSocial,
		URL:              "https://jlai.lu/feeds/c/france.xml",
		PoliticalLeaning: socialLeaning,
	},
	// Déclarations des partis politiques, depuis leur site officiel. Les
	// partis sans flux RSS accessible n'y figurent pas : RN et PCF (sites
	// protégés contre les robots), Renaissance, Reconquête et Horizons
	// (pas de flux publié).
	{
		Name:             "Lutte ouvrière",
		Kind:             KindParty,
		URL:              "https://www.lutte-ouvriere.org/rss.xml",
		PoliticalLeaning: "Extrême gauche",
	},
	{
		Name:             "La France insoumise",
		Kind:             KindParty,
		URL:              "https://lafranceinsoumise.fr/category/communiques/feed/",
		PoliticalLeaning: "Gauche radicale",
	},
	{
		Name:             "Parti socialiste",
		Kind:             KindParty,
		URL:              "https://www.parti-socialiste.fr/feed",
		PoliticalLeaning: "Gauche - social-démocratie",
	},
	{
		Name:             "Les Écologistes",
		Kind:             KindParty,
		URL:              "https://lesecologistes.fr/rss.xml",
		PoliticalLeaning: "Gauche - écologie politique",
	},
	{
		Name:             "MoDem",
		Kind:             KindParty,
		URL:              "https://www.mouvementdemocrate.fr/rss.xml",
		PoliticalLeaning: "Centre",
	},
	{
		Name:             "Les Républicains",
		Kind:             KindParty,
		URL:              "https://republicains.fr/feed/",
		PoliticalLeaning: "Droite",
	},
	{
		Name:             "Debout la France",
		Kind:             KindParty,
		URL:              "https://www.debout-la-france.fr/feed",
		PoliticalLeaning: "Droite souverainiste",
	},
}
