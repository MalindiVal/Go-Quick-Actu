import Link from "next/link";
import { api } from "@/lib/api";
import { EDITIONS, currentEdition, editionTitle, isEdition, type EditionId } from "@/lib/editions";
import { formatDay, formatTime, topicHref } from "@/lib/format";
import { LiveUpdates } from "@/components/LiveUpdates";
import { Stories } from "@/components/Stories";
import { TrendStrip } from "@/components/Trends";
import { ChipNav, Empty } from "@/components/ui";
import { AsideColumn, Columns, MainColumn, Page, Section } from "@/components/layout";

type Props = { searchParams: Promise<{ edition?: string; date?: string }> };

const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;

export default async function Home({ searchParams }: Props) {
  const sp = await searchParams;
  const edition: EditionId = isEdition(sp.edition) ? sp.edition : currentEdition();
  const date = sp.date && DATE_RE.test(sp.date) ? sp.date : undefined;

  const [digest, topics, trending] = await Promise.all([
    api.digests.get(edition, edition === "direct" ? undefined : date),
    api.sources.getTopics(),
    api.trending.press(24, 10),
  ]);

  const tabHref = (id: EditionId) => {
    const p = new URLSearchParams({ edition: id });
    if (date && id !== "direct") p.set("date", date);
    return "/?" + p.toString();
  };

  return (
    <Page>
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
        <Section
          id="tendances"
          title="Tendances des dernières 24 h"
          titleVariant="eyebrow"
          action={{ href: "/tendances", label: "Toutes les tendances →" }}
          className="section--pull-up"
        >
          <TrendStrip trends={trending.data.trends} />
        </Section>
      )}

      {digest.ok ? (
        <>
          {edition === "direct" && <LiveUpdates generatedAt={digest.data.generated_at} />}
          <Columns as="section">
            <MainColumn gap={10}>
              <h2 className="eyebrow section__eyebrow">L&apos;essentiel</h2>
              <p className="lede">{digest.data.overview}</p>
            </MainColumn>
            <AsideColumn as="div" className="subtle meta-column">
              <div>
                <strong style={{ color: "var(--ink)" }}>{digest.data.articles_count}</strong> contenus analysés
              </div>
              <div>
                Période : {formatTime(digest.data.period_start)} – {formatTime(digest.data.period_end)}
              </div>
              <div>Générée à {formatTime(digest.data.generated_at)}</div>
            </AsideColumn>
          </Columns>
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
        <Section id="types" title="Explorer par type" titleVariant="large" divided gap={14}>
          <ChipNav scroll items={topics.data.topics.map((t) => ({ href: topicHref(t), label: t }))} />
        </Section>
      )}
    </Page>
  );
}
