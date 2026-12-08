// Client de l'API Go. Appelé uniquement côté serveur (Server Components),
// donc API_URL n'est jamais exposée au navigateur et l'API n'a pas besoin
// de CORS.

export type SourceKind = "media" | "official" | "social" | "party";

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

export type DigestArticle = { title: string; link: string; source: string };

export type DigestStory = {
  title: string;
  topics: string[];
  importance: Importance;
  summary: string;
  sources: DigestSource[];
  articles: DigestArticle[];
  // Pas encore renvoyé par l'API : s'il l'est, la story mène à sa synthèse.
  keyword?: string;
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

export type SourceViewpoint = {
  source: string;
  political_leaning?: string;
  viewpoint: string;
};

export type SynthesisResponse = {
  keyword: string;
  sources_count: number;
  articles_used: Article[];
  synthesis: { summary: string; perspectives: SourceViewpoint[] };
  warning?: string;
};

export type Source = {
  name: string;
  type: SourceKind;
  political_leaning: string;
  // Type d'actualité couvert par un titre de presse spécialisée.
  specialty?: string;
};

export type ApiResult<T> =
  | { ok: true; data: T }
  | { ok: false; status: number; error: string };

export const API_URL = (process.env.API_URL ?? "http://localhost:8080").replace(/\/$/, "");

async function get<T>(path: string, revalidate: number): Promise<ApiResult<T>> {
  let res: Response;
  try {
    res = await fetch(API_URL + path, { next: { revalidate } });
  } catch {
    return { ok: false, status: 0, error: "L'API ne répond pas. Vérifie qu'elle tourne sur " + API_URL + "." };
  }
  const body = await res.json().catch(() => null);
  if (!res.ok) {
    const error = body && typeof body.error === "string" ? body.error : "Erreur " + res.status;
    return { ok: false, status: res.status, error };
  }
  return { ok: true, data: body as T };
}

const qs = (params: Record<string, string | number | undefined>) => {
  const p = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) if (v !== undefined && v !== "") p.set(k, String(v));
  return p.toString();
};

// Les éditions planifiées ne changent plus une fois générées ; le direct
// est régénéré par l'API toutes les quelques minutes.
export function getDigest(edition: string, date?: string) {
  return get<Edition>("/digest?" + qs({ edition, date }), edition === "direct" ? 60 : 300);
}

// Une synthèse coûte un appel au modèle : on la garde 15 minutes.
export function getSynthesis(keyword: string) {
  return get<SynthesisResponse>("/synthesis?" + qs({ keyword }), 900);
}

export function getTopicSynthesis(topic: string, hours: number) {
  return get<TopicSynthesis>("/synthesis/topic?" + qs({ topic, hours }), 900);
}

export function getSources() {
  return get<{ sources: Source[]; note: string }>("/sources", 3600);
}

export function getTopics() {
  return get<{ topics: string[] }>("/topics", 3600);
}
