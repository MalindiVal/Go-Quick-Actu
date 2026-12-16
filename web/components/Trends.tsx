import Link from "next/link";
import type { Trend, TrendStatus } from "@/lib/api";
import { KeywordNote } from "@/components/ui/KeywordNote";
import { KINDS, KIND_LABEL, formatTime, synthesisHref, topicHref } from "@/lib/format";

const STATUS_LABEL: Record<TrendStatus, string> = { new: "Nouveau", rising: "En hausse", steady: "Installé" };

export function TrendBadge({ status }: { status: TrendStatus }) {
  return <span className={"trend-badge trend-badge--" + status}>{STATUS_LABEL[status]}</span>;
}

// Bandeau compact de la page d'accueil : chaque sujet mène à sa synthèse.
export function TrendStrip({ trends }: { trends: Trend[] }) {
  return (
    <div className="trend-strip">
      {trends.map((t, i) => (
        <Link key={t.keyword} href={synthesisHref(t.keyword)} className="chip" title={`${t.definition ? t.definition + " — " : ""}${t.articles} articles, ${t.sources} sources`}>
          <span className="trend-rank">{i + 1}</span>
          <span>{t.keyword}</span>
          {t.status !== "steady" && <TrendBadge status={t.status} />}
        </Link>
      ))}
    </div>
  );
}

function kindsLine(t: Trend) {
  return KINDS.filter((k) => t.source_types[k])
    .map((k) => {
      const n = t.source_types[k]!;
      return `${n} ${n > 1 ? KIND_LABEL[k].many : KIND_LABEL[k].one}`;
    })
    .join(", ");
}

export function TrendList({ trends }: { trends: Trend[] }) {
  return (
    <ol className="trend-list">
      {trends.map((t, i) => (
        <li key={t.keyword} className="trend-item">
          <span className="trend-item__rank" aria-hidden="true">
            {i + 1}
          </span>
          <Link href={synthesisHref(t.keyword)} className="trend-item__title">
            {t.keyword}
          </Link>
          <TrendBadge status={t.status} />
          <KeywordNote info={t} className="trend-item__note" />
          <div className="trend-item__meta">
            <span>
              <strong style={{ color: "var(--ink)" }}>{t.articles}</strong> articles · {kindsLine(t)}
            </span>
            <span>
              {t.status === "new" ? "absent la semaine précédente" : `habituellement ${t.previous.toLocaleString("fr-FR")} par période`}
            </span>
            {t.topic && (
              <Link href={topicHref(t.topic)} className="tag tag--media" style={{ textDecoration: "none" }}>
                {t.topic}
              </Link>
            )}
            <span>dernier article à {formatTime(t.latest_at)}</span>
            {t.related && t.related.length > 0 && <span className="subtle">aussi : {t.related.join(", ")}</span>}
          </div>
        </li>
      ))}
    </ol>
  );
}
