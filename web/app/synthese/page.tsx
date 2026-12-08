import type { Metadata } from "next";
import Link from "next/link";
import { getSources, getSynthesis, type SourceKind } from "@/lib/api";
import { axisPosition, formatShort, KINDS, synthesisHref } from "@/lib/format";
import { Perspectives, type PerspectiveItem } from "@/components/Perspectives";
import { CoverageBar, CoverageLegend, Empty } from "@/components/ui";

type Props = { searchParams: Promise<{ keyword?: string }> };

export async function generateMetadata({ searchParams }: Props): Promise<Metadata> {
  const { keyword } = await searchParams;
  return { title: keyword ? `Synthèse : ${keyword}` : "Synthèses" };
}

const SUGGESTIONS = ["budget", "climat", "grève", "élections", "inflation", "santé"];

export default async function SynthesePage({ searchParams }: Props) {
  const keyword = (await searchParams).keyword?.trim();

  if (!keyword) {
    return (
      <main className="page">
        <div style={{ display: "flex", flexDirection: "column", gap: 12, maxWidth: 720 }}>
          <div className="kicker">
            <strong>Synthèse multi-sources</strong>
          </div>
          <h1 className="title-xl">Un sujet, toutes les sources</h1>
          <p className="lede muted">
            Tape un mot-clé dans la recherche : l&apos;IA rassemble les faits que toutes les sources rapportent, puis montre comment chacune
            les présente.
          </p>
        </div>
        <div className="chips">
          {SUGGESTIONS.map((s) => (
            <Link key={s} href={synthesisHref(s)} className="chip">
              {s}
            </Link>
          ))}
        </div>
      </main>
    );
  }

  const [res, sources] = await Promise.all([getSynthesis(keyword), getSources()]);

  if (!res.ok) {
    return (
      <main className="page">
        <Empty
          title={res.status === 404 ? `Aucun contenu sur « ${keyword} »` : "La synthèse n'a pas pu être générée"}
          action={{ href: "/synthese", label: "Essayer un autre sujet" }}
        >
          {res.error}
        </Empty>
      </main>
    );
  }

  const { synthesis, articles_used: articles, sources_count, warning } = res.data;

  // Type et orientation de chaque source : d'après ses articles, sinon
  // d'après la liste des sources de l'API.
  const known = new Map((sources.ok ? sources.data.sources : []).map((s) => [s.name, s]));
  const kindOf = (name: string): SourceKind | undefined =>
    articles.find((a) => a.source === name)?.source_type ?? known.get(name)?.type;

  const items: PerspectiveItem[] = synthesis.perspectives.map((p) => {
    const leaning = p.political_leaning || known.get(p.source)?.political_leaning;
    const kind = kindOf(p.source);
    return {
      source: p.source,
      kind,
      leaning,
      viewpoint: p.viewpoint,
      axis: kind === "media" || kind === "party" ? axisPosition(leaning) : null,
      link: articles.find((a) => a.source === p.source)?.link,
    };
  });

  const counts = Object.fromEntries(KINDS.map((k) => [k, 0])) as Record<SourceKind, number>;
  for (const name of new Set(articles.map((a) => a.source))) {
    const k = kindOf(name);
    if (k) counts[k]++;
  }

  const topics = [...new Set(articles.flatMap((a) => a.topics))].slice(0, 3);
  const related = [...new Set(articles.flatMap((a) => a.keywords))]
    .filter((k) => k.toLowerCase() !== keyword.toLowerCase())
    .slice(0, 8);
  const blindSpot = blindSpotText(items);
  const latest = articles.reduce((m, a) => (a.published_at > m ? a.published_at : m), articles[0]?.published_at ?? "");

  return (
    <main className="page" style={{ gap: 0 }}>
      <div className="kicker" style={{ marginBottom: 16 }}>
        <strong>Synthèse multi-sources</strong>
        {topics.length > 0 && <span>· {topics.join(", ")}</span>}
      </div>
      <h1 className="title-xl" style={{ marginBottom: 20 }}>
        « {res.data.keyword} »
      </h1>
      <div className="divider subtle" style={{ display: "flex", flexWrap: "wrap", gap: 16 }}>
        <span>
          {sources_count} source{sources_count > 1 ? "s" : ""} · {articles.length} contenu{articles.length > 1 ? "s" : ""}
        </span>
        {latest && <span>Dernier contenu : {formatShort(latest)}</span>}
      </div>

      <div className="two-col" style={{ paddingTop: 36 }}>
        <div className="two-col__main">
          {warning && <div className="note note--warn">{warning}</div>}
          <section aria-labelledby="faits" className="card facts">
            <h2 id="faits" className="section-title" style={{ marginBottom: 6 }}>
              Ce que toutes les sources rapportent
            </h2>
            <p className="subtle" style={{ marginBottom: 16 }}>
              Résumé neutre des faits communs, rédigé par l&apos;IA à partir des {articles.length} contenus.
            </p>
            <p className="lede">{synthesis.summary}</p>
          </section>
          <Perspectives items={items} />
        </div>

        <aside className="two-col__aside">
          <div id="axis-slot" />
          <section aria-labelledby="couv" className="card aside-card">
            <h2 id="couv">Couverture par type de source</h2>
            <div style={{ marginBottom: 16 }}>
              <CoverageBar counts={counts} />
            </div>
            <CoverageLegend counts={counts} />
            {blindSpot && (
              <div className="note note--sand" style={{ marginTop: 16 }}>
                <strong>Angle mort : </strong>
                {blindSpot}
              </div>
            )}
          </section>
          {related.length > 0 && (
            <section aria-labelledby="mots" className="card aside-card">
              <h2 id="mots">Mots-clés liés</h2>
              <div className="chips">
                {related.map((k) => (
                  <Link key={k} href={synthesisHref(k)} className="chip" style={{ fontSize: 13, minHeight: 36 }}>
                    {k}
                  </Link>
                ))}
              </div>
            </section>
          )}
          <section aria-labelledby="corpus">
            <h2 id="corpus" style={{ fontSize: 15, fontWeight: 600, marginBottom: 4 }}>
              Contenus utilisés ({articles.length})
            </h2>
            <div className="article-list">
              {articles.map((a) => (
                <a key={a.link} href={a.link} target="_blank" rel="noreferrer">
                  <span>
                    {a.source} · {formatShort(a.published_at)}
                  </span>
                  <span>{a.title}</span>
                </a>
              ))}
            </div>
          </section>
        </aside>
      </div>
    </main>
  );
}

// Signale les zones de l'axe gauche–droite qu'aucun média ni parti n'a
// couvertes, quand au moins deux sources sont placées sur l'axe.
function blindSpotText(items: PerspectiveItem[]): string | null {
  const pos = items.map((i) => i.axis).filter((a): a is number => a !== null);
  if (pos.length < 2) return null;
  const missing = [
    !pos.some((p) => p < 35) && "de gauche",
    !pos.some((p) => p >= 35 && p <= 65) && "du centre",
    !pos.some((p) => p > 65) && "de droite",
  ].filter(Boolean) as string[];
  if (missing.length === 0) return null;
  return `aucun média ni parti ${missing.join(" ou ")} n'a traité ce sujet.`;
}
