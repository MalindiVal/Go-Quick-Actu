"use client";

import { useVotes } from "@/hooks";
import { formatShort, votesHref } from "@/lib/format";
import { ListSkeleton } from "@/components/ui/skeletons/ListSkeleton";
import { LawVotes, VoteLegend } from "@/components/LawVotes";
import { ChipNav, Empty } from "@/components/ui";
import { Page, PageHeader } from "@/components/layout";

const SUGGESTIONS = ["finances", "sécurité sociale", "logement", "agricole", "énergie"];

export function VotesView({ query = "" }: { query?: string }) {
  const { data, error, status, loading } = useVotes(query, query ? 50 : 30);

  return (
    <Page busy={loading && !data}>
      <PageHeader
        title="Votes au Parlement"
        lede="Comment l'Assemblée nationale et le Sénat ont voté chaque loi, et la position de chaque groupe politique. Seuls les votes sur l'ensemble d'un texte sont repris, pas ceux sur les amendements."
        maxWidth={760}
      >
        <form action="/votes" role="search" className="search votes-search">
          <label htmlFor="votes-q" className="sr-only">
            Chercher une loi
          </label>
          <input id="votes-q" name="q" type="search" defaultValue={query} placeholder="Chercher une loi (ex. retraites)" />
        </form>
        <ChipNav items={SUGGESTIONS.map((s) => ({ href: votesHref(s), label: s, current: s === query }))} />
      </PageHeader>

      {data ? (
        data.laws.length > 0 ? (
          <>
            <div className="votes-meta">
              <VoteLegend />
              <p className="subtle">
                {query ? `${data.laws.length} loi${data.laws.length > 1 ? "s" : ""} sur « ${query} »` : `Les ${data.laws.length} lois votées le plus récemment, sur ${data.total}`}
                {" · "}mis à jour le {formatShort(data.updated_at)}
              </p>
            </div>
            <div className="laws">
              {data.laws.map((l) => (
                <LawVotes key={l.title} law={l} headingLevel={2} />
              ))}
            </div>
            <p className="subtle">{data.note}</p>
          </>
        ) : (
          <Empty title={`Aucune loi votée sur « ${query} »`} action={{ href: "/votes", label: "Toutes les lois" }}>
            Essaie un autre mot du titre de la loi.
          </Empty>
        )
      ) : loading ? (
        <ListSkeleton rows={6} h={160} />
      ) : (
        <Empty title={status === 503 ? "Votes en cours de chargement" : "Impossible de charger les votes"} action={{ href: votesHref(query), label: "Réessayer" }}>
          {error}
        </Empty>
      )}
    </Page>
  );
}
