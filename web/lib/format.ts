import type { SourceKind } from "./api";

export const KINDS: SourceKind[] = ["media", "official", "ngo", "social", "party"];

export const KIND_LABEL: Record<SourceKind, { one: string; many: string; tag: string }> = {
  media: { one: "média", many: "médias", tag: "Média" },
  official: { one: "officiel", many: "officiels", tag: "Officiel" },
  social: { one: "réseau social", many: "réseaux sociaux", tag: "Réseau social" },
  party: { one: "parti", many: "partis", tag: "Parti" },
  ngo: { one: "association", many: "associations et ONG", tag: "Association" },
};

// Rappel affiché sur chaque contenu qui n'est pas un article de presse.
export const KIND_WARNING: Partial<Record<SourceKind, string>> = {
  official: "Point de vue de l'institution.",
  social: "Publications non vérifiées.",
  party: "Déclaration partisane, attribuée au parti.",
  ngo: "Point de vue d'une association, qui défend une cause.",
};

export function countKinds(sources: { type?: SourceKind }[]): Record<SourceKind, number> {
  const c: Record<SourceKind, number> = { media: 0, official: 0, social: 0, party: 0, ngo: 0 };
  for (const s of sources) if (s.type) c[s.type]++;
  return c;
}

export function kindsText(c: Record<SourceKind, number>): string {
  return KINDS.filter((k) => c[k] > 0)
    .map((k) => c[k] + " " + (c[k] > 1 ? KIND_LABEL[k].many : KIND_LABEL[k].one))
    .join(" · ");
}

// Place une orientation politique (texte de sources.go) sur un axe
// gauche (0) – droite (100). null : hors axe (institutions, réseaux
// sociaux) ou orientation inconnue. Les cas les plus précis d'abord.
const AXIS: [string, number][] = [
  ["extrême gauche", 5],
  ["gauche radicale", 13],
  ["centre gauche", 40],
  ["centre droit", 62],
  ["droite souverainiste", 88],
  ["gauche", 26],
  ["droite", 76],
  ["centre", 52],
  ["neutre", 50],
  ["peu marquée", 50],
];

export function axisPosition(leaning?: string): number | null {
  if (!leaning) return null;
  const l = leaning.toLowerCase();
  if (l.startsWith("institutionnel") || l.startsWith("réseau social")) return null;
  for (const [needle, pos] of AXIS) if (l.includes(needle)) return pos;
  return null;
}

const paris = (opts: Intl.DateTimeFormatOptions) =>
  new Intl.DateTimeFormat("fr-FR", { timeZone: "Europe/Paris", ...opts });

export function formatTime(iso: string): string {
  return paris({ hour: "2-digit", minute: "2-digit" }).format(new Date(iso)).replace(":", " h ");
}

export function formatDay(iso: string | Date): string {
  const s = paris({ weekday: "long", day: "numeric", month: "long", year: "numeric" }).format(new Date(iso));
  return s.charAt(0).toUpperCase() + s.slice(1);
}

export function formatShort(iso: string): string {
  return paris({ day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" }).format(new Date(iso));
}

export function synthesisHref(keyword: string) {
  return "/synthese?keyword=" + encodeURIComponent(keyword);
}

export function countryHref(code: string) {
  return "/pays/" + code.toLowerCase();
}

// Drapeau d'un pays (code ISO à deux lettres) en émoji. Certains systèmes,
// comme Windows, l'affichent sous forme de deux lettres.
export function flag(code: string): string {
  return [...code.toUpperCase()].map((c) => String.fromCodePoint(0x1f1e6 + c.charCodeAt(0) - 65)).join("");
}

// « 24 novembre 2026 », pour une date AAAA-MM-JJ.
export function formatDate(day: string): string {
  return new Intl.DateTimeFormat("fr-FR", { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" }).format(new Date(day + "T00:00:00Z"));
}

export function votesHref(query = "") {
  return query ? "/votes?q=" + encodeURIComponent(query) : "/votes";
}

export function topicHref(topic: string) {
  return "/types/" + encodeURIComponent(topic);
}
