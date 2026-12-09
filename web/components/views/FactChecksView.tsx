"use client";

import { useFactChecks } from "@/hooks";
import { FactCheckArticles } from "@/components/FactChecks";
import { ListSkeleton } from "@/components/ui/skeletons/ListSkeleton";
import { ChipNav, Empty } from "@/components/ui";
import { Page, PageHeader } from "@/components/layout";

const PERIODS = [
  { hours: 48, label: "48 h" },
  { hours: 168, label: "7 jours" },
  { hours: 720, label: "30 jours" },
];

export function FactChecksView({ heures }: { heures?: string }) {
  const hours = PERIODS.find((p) => String(p.hours) === heures)?.hours ?? 168;
  const { data, error, loading } = useFactChecks(hours, 60);

  return (
    <Page busy={loading && !data}>
      <PageHeader
        title="Vérifications des faits"
        lede="Les derniers articles des rubriques de fact-checking : rumeurs démenties, chiffres vérifiés, déclarations confrontées aux faits. Chaque synthèse montre aussi les vérifications sur son sujet."
        aside={
          <ChipNav
            label="Période"
            items={PERIODS.map((p) => ({ href: "/verifications?heures=" + p.hours, label: p.label, current: p.hours === hours }))}
          />
        }
      >
        {data && <p className="subtle">Sources : {data.sources.join(", ")}.</p>}
      </PageHeader>

      {data ? (
        data.articles.length === 0 ? (
          <Empty title="Aucune vérification">Aucun article de fact-checking sur cette période. Les sources sont lues à chaque mise à jour des articles.</Empty>
        ) : (
          <FactCheckArticles articles={data.articles} withDescription />
        )
      ) : loading ? (
        <ListSkeleton rows={6} h={88} />
      ) : (
        <Empty title="Impossible de charger les vérifications">{error}</Empty>
      )}
    </Page>
  );
}
