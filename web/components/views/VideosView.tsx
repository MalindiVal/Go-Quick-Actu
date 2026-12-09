"use client";

import { useVideos } from "@/hooks";
import { formatShort } from "@/lib/format";
import { GridSkeleton } from "@/components/ui/skeletons/GridSkeleton";
import { VideoPlayer } from "@/components/VideoPlayer";
import { ChipNav, Empty, KeywordChips, SourceName } from "@/components/ui";
import { Grid, Page, PageHeader } from "@/components/layout";

const PERIODS = [
  { hours: 24, label: "24 h" },
  { hours: 48, label: "48 h" },
  { hours: 168, label: "7 jours" },
];

export function VideosView({ heures, chaine }: { heures?: string; chaine?: string }) {
  const hours = PERIODS.find((p) => String(p.hours) === heures)?.hours ?? 48;
  const { data, error, loading } = useVideos(hours, 60);
  const channel = data && chaine && data.channels.includes(chaine) ? chaine : undefined;
  const videos = data ? data.videos.filter((v) => !channel || v.source === channel) : [];
  const href = (h: number, c?: string) => "/videos?" + new URLSearchParams({ heures: String(h), ...(c ? { chaine: c } : {}) }).toString();

  return (
    <Page busy={loading && !data}>
      <PageHeader
        title="Vidéos"
        lede="Les dernières vidéos des chaînes YouTube d'information suivies, classées par l'IA comme les articles. La vidéo ne se charge depuis YouTube qu'au moment où tu la lances."
        aside={
          <ChipNav label="Période" items={PERIODS.map((p) => ({ href: href(p.hours, channel ?? chaine), label: p.label, current: p.hours === hours }))} />
        }
      />

      {data && data.channels.length > 1 && (
        <ChipNav
          label="Chaîne"
          items={[
            { href: href(hours), label: "Toutes les chaînes", current: !channel },
            ...data.channels.map((c) => ({ href: href(hours, c), label: c, current: c === channel })),
          ]}
        />
      )}

      {data ? (
        videos.length === 0 ? (
          <Empty title="Aucune vidéo">Aucune vidéo publiée sur cette période. Les chaînes sont lues à chaque mise à jour des articles.</Empty>
        ) : (
          <Grid min={300} gap="32px 24px">
            {videos.map((v) => (
              <article key={v.link} className="video-card">
                <VideoPlayer link={v.link} title={v.title} image={v.image} />
                <div className="video-card__meta subtle">
                  <SourceName name={v.source} size={16} /> · {formatShort(v.published_at)}
                  {v.topics.length > 0 && <> · {v.topics.slice(0, 2).join(", ")}</>}
                </div>
                <h2 className="video-card__title">
                  <a href={v.link} target="_blank" rel="noreferrer">
                    {v.title}
                  </a>
                </h2>
                <KeywordChips keywords={v.keywords.slice(0, 3)} />
              </article>
            ))}
          </Grid>
        )
      ) : loading ? (
        <GridSkeleton cards={6} h={260} />
      ) : (
        <Empty title="Impossible de charger les vidéos">{error}</Empty>
      )}
    </Page>
  );
}
