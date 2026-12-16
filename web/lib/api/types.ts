// Types des réponses de l'API Go.

export type SourceKind = "media" | "official" | "social" | "party" | "ngo";

export type Rating = {
  source: "imdb" | "metacritic" | "opencritic" | "rotten_tomatoes" | string;
  label: string;
  value: string;
  score: number; // sur 100
  max: number;
  count?: number;
  note?: string;
  url?: string;
};

// Film, série ou jeu dont parle un contenu, avec ses notes.
export type Work = { kind: "film" | "series" | "game"; title: string; year?: number; ratings: Rating[] };

export type Article = {
  title: string;
  link: string;
  description: string;
  source: string;
  source_type?: SourceKind;
  published_at: string;
  keywords: string[];
  political_leaning?: string;
  topics: string[];
  // Codes ISO des pays dont parle le contenu, le principal en premier.
  countries?: string[];
  image?: string;
  work?: Work;
};

export type Importance = {
  rank: number;
  level: number;
  label: string;
  score: number;
  model_rating: number;
  source_count: number;
  source_kinds: number;
};

export type DigestSource = {
  name: string;
  type?: SourceKind;
  political_leaning?: string;
};

export type DigestArticle = { title: string; link: string; source: string; image?: string };

export type DigestStory = {
  title: string;
  topics: string[];
  importance: Importance;
  summary: string;
  sources: DigestSource[];
  articles: DigestArticle[];
  // Pas encore renvoyé par l'API : s'il l'est, la story mène à sa synthèse.
  keyword?: string;
  // Image d'un des articles, de la presse en priorité.
  image?: string;
  work?: Work;
};

export type Edition = {
  edition: string;
  date: string;
  period_start: string;
  period_end: string;
  generated_at: string;
  articles_count: number;
  overview: string;
  stories: DigestStory[];
};

export type TopicSynthesis = {
  topic: string;
  period_start: string;
  period_end: string;
  articles_count: number;
  overview: string;
  stories: DigestStory[];
};

export type Country = { code: string; name: string };

export type CountrySynthesis = Omit<TopicSynthesis, "topic"> & { country: Country };

export type CountriesResponse = {
  period_start: string;
  period_end: string;
  countries: (Country & { articles: number })[];
};

export type Chamber = "assemblee" | "senat";

export type GroupPosition = "pour" | "contre" | "abstention" | "partagé";

export type GroupVote = {
  name: string;
  short?: string;
  members: number;
  pour: number;
  contre: number;
  abstention: number;
  non_votants: number;
  position: GroupPosition;
};

// Vote d'une chambre sur l'ensemble d'un texte.
export type ParliamentVote = {
  chamber: Chamber;
  number: number;
  date: string;
  stage?: string;
  adopted: boolean;
  votants: number;
  pour: number;
  contre: number;
  abstention: number;
  non_votants: number;
  groups: GroupVote[];
  url: string;
};

// Un texte de loi et les votes des deux chambres, du plus ancien au plus récent.
export type Law = { title: string; last_date: string; votes: ParliamentVote[] };

export type VotesResponse = { laws: Law[]; total: number; updated_at: string; note: string };

export type SourceViewpoint = {
  source: string;
  political_leaning?: string;
  viewpoint: string;
};

export type KeywordCategory =
  | "Personnalité"
  | "Lieu"
  | "Institution"
  | "Entreprise"
  | "Média"
  | "Équipe"
  | "Mouvement"
  | "Affaire"
  | "Événement"
  | "Loi"
  | "Fonction"
  | "Œuvre"
  | "Produit"
  | "Thème";

// Ce qu'on sait d'un mot-clé : sa catégorie (choisie par l'IA), sa
// définition et la page Wikipédia dont elle vient.
export type KeywordDefinition = { category?: KeywordCategory; definition?: string; definition_url?: string };

export type SynthesisResponse = {
  keyword: string;
  sources_count: number;
  articles_used: Article[];
  synthesis: { summary: string; perspectives: SourceViewpoint[] };
  warning?: string;
  // Lois votées au Parlement dont le titre correspond au mot-clé.
  votes?: Law[];
  // Par mot-clé en minuscules ; seulement les mots-clés déjà définis.
  definitions?: Record<string, KeywordDefinition>;
};

export type Source = {
  name: string;
  type: SourceKind;
  // Page d'accueil de la source (ou sa chaîne YouTube).
  site: string;
  political_leaning: string;
  // Type d'actualité couvert par un titre de presse spécialisée.
  specialty?: string;
  investigative?: boolean;
  // Chaîne YouTube : ses contenus sont des vidéos.
  video?: boolean;
  // Rubrique ou média de vérification des faits.
  factcheck?: boolean;
};

export type TrendStatus = "new" | "rising" | "steady";

export type Trend = {
  keyword: string;
  related?: string[];
  score: number;
  articles: number;
  sources: number;
  source_types: Partial<Record<SourceKind, number>>;
  previous: number;
  status: TrendStatus;
  topic?: string;
  latest_at: string;
} & KeywordDefinition;

export type TrendingResponse = { hours: number; from: string; to: string; compared_to: string; trends: Trend[] };

export type SocialItem = {
  title: string;
  url?: string;
  traffic?: string;
  weight: number;
  comments?: number;
  community?: string;
  published_at: string;
  press?: { keyword: string; articles: number; sources: number };
};

export type SocialPlatform = {
  id: string;
  label: string;
  kind: "search" | "social";
  available: boolean;
  reason?: string;
  items: SocialItem[];
};

export type SocialTrendingResponse = { press_window_hours: number; platforms: SocialPlatform[] };

export type VideosResponse = { hours: number; channels: string[]; videos: Article[] };

export type VerdictTone = "false" | "mixed" | "true" | "other";

// Vérification publiée d'une affirmation (Google Fact Check Tools).
export type FactCheckReview = {
  claim: string;
  claimant?: string;
  claim_date?: string;
  publisher: string;
  title?: string;
  url: string;
  review_date?: string;
  verdict: string;
  tone: VerdictTone;
};

export type FactChecksResponse = {
  keyword: string;
  hours: number;
  sources: string[];
  // Articles des sources de fact-checking.
  articles: Article[];
  // Verdicts Google Fact Check : seulement avec un mot-clé et une clé d'API.
  reviews: FactCheckReview[];
  reviews_enabled: boolean;
  reviews_error?: string;
};

export type SourcesResponse = { sources: Source[]; note: string };

export type TopicsResponse = { topics: string[] };

export type AggregateResponse = { message?: string };

// Résultat d'un appel : les pages affichent l'erreur au lieu de planter.
// status vaut 0 quand l'API ne répond pas.
export type ApiResult<T> =
  | { ok: true; status: number; data: T }
  | { ok: false; status: number; error: string };
