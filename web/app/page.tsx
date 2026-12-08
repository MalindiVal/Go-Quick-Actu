import Link from "next/link";
import { getDigest, getTopics, getTrending } from "@/lib/api";
import { EDITIONS, currentEdition, editionTitle, isEdition, type EditionId } from "@/lib/editions";
import { formatDay, formatTime, topicHref } from "@/lib/format";
import { Stories } from "@/components/Stories";
import { TrendStrip } from "@/components/Trends";
import { Empty } from "@/components/ui";

type Props = { searchParams: Promise<{ edition?: string; date?: string }> };

const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;

export default async function Home({ searchParams }: Props) {
  const sp = await searchParams;
  const edition: EditionId = isEdition(sp.edition) ? sp.edition : currentEdition();
  const date = sp.date && DATE_RE.test(sp.date) ? sp.date : undefined;

  const [digest, topics, trending] = await Promise.all([
    getDigest(edition, edition === "direct" ? undefined : date),
    getTopics(),
    getTrending(24, 10),
  ]);

  const tabHref = (id: EditionId) => {
    const p = new URLSearchParams({ edition: id });
    if (date && id !== "direct") p.set("date", date);
    return "/?" + p.toString();
  };

  return (
    <main className="page">
      <section className="divider" style={{ display: "flex", flexWrap: "wrap", alignItems: "flex-end", gap: "20px 32px" }}>
        <div style={{ flex: "1 1 360px" }}>
          <div className="kicker" style={{ marginBottom: 6 }}>
            {formatDay(digest.ok ? digest.data.period_end : date ? date + "T12:00:00" : new Date())}
          </div>
          <h1 className="title-xl">{editionTitle(edition)}</h1>
        </div>
        <nav aria-label="Éditions du jour" className="tabs">
          {EDITIONS.map((e) => (
            <Link key={e.id} href={tabHref(e.id)} className="tab" aria-current={e.id === edition ? "page" : undefined}>
              {e.id === "direct" && <span className="live-dot" aria-hidden="true" />}
              <span>{e.label}</span>
              <small>{e.sub}</small>
            </Link>
          ))}
        </nav>
      </section>

      {trending.ok && trending.data.trends.length > 0 && (
        <section aria-labelledby="tendances" style={{ display: "flex", flexDirection: "column", gap: 12, marginTop: -16 }}>
          <div style={{ display: "flex", alignItems: "baseline", justifyContent: "space-between", gap: 16 }}>
            <h2 id="tendances" className="eyebrow" style={{ color: "var(--ink)" }}>
              Tendances des dernières 24 h
            </h2>
            <Link href="/tendances" className="subtle">
              Toutes les tendances →
            </Link>
          </div>
          <TrendStrip trends={trending.data.trends} />
        </section>
      )}

      {digest.ok ? (
        <>
          <section className="two-col">
            <div className="two-col__main" style={{ gap: 10 }}>
              <h2 className="eyebrow" style={{ color: "var(--ink)" }}>
                L&apos;essentiel
              </h2>
              <p className="lede">{digest.data.overview}</p>
            </div>
            <div className="two-col__aside subtle" style={{ gap: 8, paddingTop: 24 }}>
              <div>
                <strong style={{ color: "var(--ink)" }}>{digest.data.articles_count}</strong> contenus analysés
              </div>
              <div>
                Période : {formatTime(digest.data.period_start)} – {formatTime(digest.data.period_end)}
              </div>
              <div>Générée à {formatTime(digest.data.generated_at)}</div>
            </div>
          </section>
          {digest.data.stories.length > 0 ? (
            <Stories stories={digest.data.stories} />
          ) : (
            <Empty title="Aucun événement retenu">Cette édition ne contient aucun événement.</Empty>
          )}
        </>
      ) : digest.status === 404 ? (
        <Empty title="Cette édition n'est pas disponible" action={{ href: "/?edition=direct", label: "Voir le direct" }}>
          {digest.error}
        </Empty>
      ) : (
        <Empty title="Impossible de charger l'édition">{digest.error}</Empty>
      )}

      {topics.ok && (
        <section aria-labelledby="types" style={{ display: "flex", flexDirection: "column", gap: 14, borderTop: "1px solid #ddd6c8", paddingTop: 28 }}>
          <h2 id="types" className="title-l" style={{ fontSize: 24 }}>
            Explorer par type
          </h2>
          <div className="chips chips--scroll">
            {topics.data.topics.map((t) => (
              <Link key={t} href={topicHref(t)} className="chip">
                {t}
              </Link>
            ))}
          </div>
        </section>
      )}
    </main>
  );
}
