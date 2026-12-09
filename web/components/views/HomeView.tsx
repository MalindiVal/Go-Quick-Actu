"use client";

import Link from "next/link";
import { useDigest, useTopics, useTrending } from "@/hooks";
import { EDITIONS, editionTitle, type EditionId } from "@/lib/editions";
import { formatDay, formatTime, topicHref } from "@/lib/format";
import { LiveUpdates } from "@/components/LiveUpdates";
import { StoriesSkeleton } from "@/components/ui/skeletons/StoriesSkeleton";
import { Stories } from "@/components/Stories";
import { TrendStrip } from "@/components/Trends";
import { ChipNav, Empty, Skeleton } from "@/components/ui";
import { AsideColumn, Columns, MainColumn, Page, Section } from "@/components/layout";

export function HomeView({ edition, date }: { edition: EditionId; date?: string }) {
  const digest = useDigest(edition, edition === "direct" ? undefined : date);
  const topics = useTopics();
  const trending = useTrending(24, 10);

  const tabHref = (id: EditionId) => {
    const p = new URLSearchParams({ edition: id });
    if (date && id !== "direct") p.set("date", date);
    return "/?" + p.toString();
  };

  return (
    <Page busy={digest.loading && !digest.data}>
      <section className="divider" style={{ display: "flex", flexWrap: "wrap", alignItems: "flex-end", gap: "20px 32px" }}>
        <div style={{ flex: "1 1 360px" }}>
          <div className="kicker" style={{ marginBottom: 6 }}>
            {digest.data ? formatDay(digest.data.period_end) : date ? formatDay(date + "T12:00:00") : <Skeleton h={14} w={160} />}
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

      {trending.data && trending.data.trends.length > 0 && (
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

      {digest.data ? (
        <>
          {edition === "direct" && <LiveUpdates generatedAt={digest.data.generated_at} onShow={digest.refresh} pending={digest.loading} />}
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
      ) : digest.loading ? (
        <StoriesSkeleton />
      ) : digest.status === 404 ? (
        <Empty title="Cette édition n'est pas disponible" action={{ href: "/?edition=direct", label: "Voir le direct" }}>
          {digest.error}
        </Empty>
      ) : (
        <Empty title="Impossible de charger l'édition">{digest.error}</Empty>
      )}

      {topics.data && (
        <Section id="types" title="Explorer par type" titleVariant="large" divided gap={14}>
          <ChipNav scroll items={topics.data.topics.map((t) => ({ href: topicHref(t), label: t }))} />
        </Section>
      )}
    </Page>
  );
}
