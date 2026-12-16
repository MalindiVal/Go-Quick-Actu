"use client";

import Link from "next/link";
import { useFactChecksFor, useSources, useSynthesis } from "@/hooks";
import type { SourceKind } from "@/lib/api/types";
import { axisPosition, formatShort, KINDS, synthesisHref, votesHref } from "@/lib/format";
import { isVideo } from "@/lib/video";
import { ArticleImage } from "@/components/ArticleImage";
import { FactCheckArticles, FactCheckReviews } from "@/components/FactChecks";
import { LawVotes, VoteLegend } from "@/components/LawVotes";
import { Perspectives, type PerspectiveItem } from "@/components/Perspectives";
import { Ratings } from "@/components/Ratings";
import { SynthesisSkeleton } from "@/components/ui/skeletons/SynthesisSkeleton";
import { VideoPlayer } from "@/components/VideoPlayer";
import { CoverageBar, CoverageLegend, Empty, KeywordChips, KeywordNote, SourceName } from "@/components/ui";
import { AsideCard, AsideColumn, Columns, MainColumn, Page, Section } from "@/components/layout";

export function SynthesisView({ keyword }: { keyword: string }) {
  const res = useSynthesis(keyword);
  const sources = useSources();
  const checks = useFactChecksFor(keyword);

  if (!res.data) {
    return (
      <Page busy={res.loading}>
        {res.loading ? (
          <SynthesisSkeleton />
        ) : (
          <Empty
            title={res.status === 404 ? `Aucun contenu sur « ${keyword} »` : "La synthèse n'a pas pu être générée"}
            action={{ href: "/synthese", label: "Essayer un autre sujet" }}
          >
            {res.error}
          </Empty>
        )}
      </Page>
    );
  }

  const data = res.data;
  const { synthesis, articles_used: articles, sources_count, warning } = data;

  // Type et orientation de chaque source : d'après ses articles, sinon
  // d'après la liste des sources de l'API.
  const known = new Map((sources.data?.sources ?? []).map((s) => [s.name, s]));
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
  const infoOf = (k: string) => data.definitions?.[k.trim().replace(/\s+/g, " ").toLowerCase()];
  // Mots-clés liés qui ont une définition ; les autres restent de simples liens.
  const glossary = related.filter((k) => infoOf(k)?.definition).slice(0, 5);
  const others = related.filter((k) => !glossary.includes(k));
  const blindSpot = blindSpotText(items);
  // Image d'en-tête : celle d'un article de presse écrite, sinon de n'importe
  // quel contenu (les miniatures YouTube ont souvent des bandes noires).
  const cover =
    articles.find((a) => a.image && a.source_type === "media" && !isVideo(a.link)) ?? articles.find((a) => a.image && !isVideo(a.link));
  const videos = articles.filter((a) => isVideo(a.link)).slice(0, 4);
  // Œuvre notée la plus citée parmi les contenus (film, série ou jeu).
  const work = articles.find((a) => a.work && a.work.ratings.length > 0)?.work;
  const latest = articles.reduce((m, a) => (a.published_at > m ? a.published_at : m), articles[0]?.published_at ?? "");

  return (
    <Page flush>
      <div className="kicker" style={{ marginBottom: 16 }}>
        <strong>Synthèse multi-sources</strong>
        {topics.length > 0 && <span>· {topics.join(", ")}</span>}
      </div>
      <h1 className="title-xl" style={{ marginBottom: 20 }}>
        « {data.keyword} »
      </h1>
      <KeywordNote info={infoOf(data.keyword)} className="keyword-note--lead" />
      {work && (
        <div style={{ marginBottom: 20 }}>
          <Ratings work={work} />
        </div>
      )}
      {cover && <ArticleImage src={cover.image} credit={cover.source} className="synthesis-cover" />}
      <div className="divider subtle" style={{ display: "flex", flexWrap: "wrap", gap: 16 }}>
        <span>
          {sources_count} source{sources_count > 1 ? "s" : ""} · {articles.length} contenu{articles.length > 1 ? "s" : ""}
        </span>
        {latest && <span>Dernier contenu : {formatShort(latest)}</span>}
      </div>

      <Columns className="synthesis-body">
        <MainColumn>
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
          {data.votes && data.votes.length > 0 && (
            <Section
              id="parlement"
              title="Au Parlement"
              lede="Les votes de l'Assemblée nationale et du Sénat sur les lois liées à ce sujet. L'IA en tient compte dans le résumé."
              action={{ href: votesHref(keyword), label: "Tous les votes →" }}
              gap={16}
            >
              <VoteLegend />
              {data.votes.map((l) => (
                <LawVotes key={l.title} law={l} />
              ))}
            </Section>
          )}
          {checks.data && (checks.data.reviews.length > 0 || checks.data.articles.length > 0) && (
            <Section
              id="verifications"
              title="Vérifications des faits"
              lede="Ce que les fact-checkeurs ont vérifié sur ce sujet ces 30 derniers jours : rumeurs, chiffres, déclarations."
              gap={16}
            >
              <FactCheckReviews reviews={checks.data.reviews} />
              <FactCheckArticles articles={checks.data.articles} />
            </Section>
          )}
          {videos.length > 0 && (
            <Section id="videos" title="En vidéo" gap={0}>
              <div className="synthesis-videos">
                {videos.map((v) => (
                  <figure key={v.link}>
                    <VideoPlayer link={v.link} title={v.title} image={v.image} />
                    <figcaption className="subtle">
                      <SourceName name={v.source} size={14} /> · {v.title}
                    </figcaption>
                  </figure>
                ))}
              </div>
            </Section>
          )}
        </MainColumn>

        <AsideColumn>
          <div id="axis-slot" />
          <AsideCard id="couv" title="Couverture par type de source">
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
          </AsideCard>
          {related.length > 0 && (
            <AsideCard id="mots" title="Mots-clés liés">
              {glossary.length > 0 && (
                <dl className="glossary">
                  {glossary.map((k) => (
                    <div key={k}>
                      <dt>
                        <Link href={synthesisHref(k)}>{k}</Link>
                      </dt>
                      <dd>
                        <KeywordNote info={infoOf(k)} />
                      </dd>
                    </div>
                  ))}
                </dl>
              )}
              <KeywordChips keywords={others} />
            </AsideCard>
          )}
          <section aria-labelledby="corpus">
            <h2 id="corpus" style={{ fontSize: 15, fontWeight: 600, marginBottom: 4 }}>
              Contenus utilisés ({articles.length})
            </h2>
            <div className="article-list">
              {articles.map((a) => (
                <a key={a.link} href={a.link} target="_blank" rel="noreferrer" className={a.image ? "has-thumb" : undefined}>
                  <ArticleImage src={a.image} className="article-thumb" />
                  <span className={isVideo(a.link) ? "is-video" : undefined}>
                    <SourceName name={a.source} size={14} /> · {formatShort(a.published_at)}
                  </span>
                  <span>{a.title}</span>
                </a>
              ))}
            </div>
          </section>
        </AsideColumn>
      </Columns>
    </Page>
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
