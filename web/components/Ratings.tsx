import type { Work } from "@/lib/api";

const KIND_LABEL: Record<Work["kind"], string> = { film: "Film", series: "Série", game: "Jeu" };

// Couleur selon la convention de Metacritic : vert à partir de 75,
// jaune de 50 à 74, rouge en dessous.
const tone = (score: number) => (score >= 75 ? "good" : score >= 50 ? "mixed" : "bad");

const countText = (source: string, n?: number) => {
  if (!n) return "";
  const v = n.toLocaleString("fr-FR");
  return source === "imdb" ? `${v} votes` : `${v} critiques`;
};

// Notes d'une œuvre (IMDb, Metacritic, OpenCritic…). Rien si elle n'en a pas.
export function Ratings({ work, compact = false }: { work?: Work; compact?: boolean }) {
  if (!work || work.ratings.length === 0) return null;
  return (
    <div className="ratings" aria-label={`Notes de ${work.title}`}>
      {!compact && (
        <span className="ratings__work">
          {KIND_LABEL[work.kind]} · {work.title}
          {work.year ? ` (${work.year})` : ""}
        </span>
      )}
      {work.ratings.map((r) => {
        const title = [r.label, r.value + (r.max === 10 ? "/10" : "/100"), r.note, countText(r.source, r.count)].filter(Boolean).join(" · ");
        const body = (
          <>
            <span className="rating__label">{r.label}</span>
            <span className={"rating__value rating__value--" + tone(r.score)}>{r.value}</span>
            {!compact && r.note && <span className="rating__note">{r.note}</span>}
          </>
        );
        return r.url ? (
          <a key={r.source} href={r.url} target="_blank" rel="noopener noreferrer" className="rating" title={title}>
            {body}
          </a>
        ) : (
          <span key={r.source} className="rating" title={title}>
            {body}
          </span>
        );
      })}
    </div>
  );
}
