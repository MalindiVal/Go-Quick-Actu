import type { Article, FactCheckReview, VerdictTone } from "@/lib/api";
import { formatShort } from "@/lib/format";
import { ArticleImage } from "./ArticleImage";
import { SourceName } from "./ui";

const TONE_LABEL: Record<VerdictTone, string> = {
  false: "Affirmation jugée fausse",
  mixed: "Affirmation jugée en partie vraie ou trompeuse",
  true: "Affirmation jugée vraie",
  other: "Verdict",
};

// Verdict tel que le vérificateur l'a formulé (« Faux », « Trompeur »…),
// coloré selon son sens : rouge faux, ambre nuancé, vert vrai.
export function Verdict({ verdict, tone }: { verdict: string; tone: VerdictTone }) {
  return (
    <span className={"verdict verdict--" + tone} title={TONE_LABEL[tone]}>
      {verdict}
    </span>
  );
}

// Affirmations vérifiées, avec leur verdict et le lien vers la vérification.
export function FactCheckReviews({ reviews }: { reviews: FactCheckReview[] }) {
  if (reviews.length === 0) return null;
  return (
    <ul className="factchecks">
      {reviews.map((r) => (
        <li key={r.url} className="factcheck">
          <Verdict verdict={r.verdict} tone={r.tone} />
          <div className="factcheck__body">
            <p className="factcheck__claim">« {r.claim} »</p>
            <p className="subtle">
              {r.claimant && <>Affirmé par {r.claimant} · </>}
              Vérifié par{" "}
              <a href={r.url} target="_blank" rel="noreferrer">
                {r.publisher}
              </a>
              {r.review_date && <> · {formatShort(r.review_date)}</>}
            </p>
          </div>
        </li>
      ))}
    </ul>
  );
}

// Articles des rubriques de vérification (Les Décodeurs, CheckNews…).
export function FactCheckArticles({ articles, withDescription }: { articles: Article[]; withDescription?: boolean }) {
  if (articles.length === 0) return null;
  return (
    <ul className="factcheck-articles">
      {articles.map((a) => (
        <li key={a.link} className={a.image ? "has-thumb" : undefined}>
          <ArticleImage src={a.image} className="article-thumb" />
          <div>
            <p className="subtle factcheck-articles__meta">
              <SourceName name={a.source} size={14} /> · {formatShort(a.published_at)}
            </p>
            <a href={a.link} target="_blank" rel="noreferrer" className="factcheck-articles__title">
              {a.title}
            </a>
            {withDescription && a.description && <p className="muted factcheck-articles__desc">{a.description}</p>}
          </div>
        </li>
      ))}
    </ul>
  );
}
