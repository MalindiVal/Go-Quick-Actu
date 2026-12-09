import type { Metadata } from "next";
import { api } from "@/lib/api";
import { FactCheckArticles } from "@/components/FactChecks";
import { ChipNav, Empty } from "@/components/ui";
import { Page, PageHeader } from "@/components/layout";

export const metadata: Metadata = { title: "Vérifications des faits" };

const PERIODS = [
  { hours: 48, label: "48 h" },
  { hours: 168, label: "7 jours" },
  { hours: 720, label: "30 jours" },
];

type Props = { searchParams: Promise<{ heures?: string }> };

export default async function FactChecksPage({ searchParams }: Props) {
  const sp = await searchParams;
  const hours = PERIODS.find((p) => String(p.hours) === sp.heures)?.hours ?? 168;
  const res = await api.factchecks.latest(hours, 60);

  return (
    <Page>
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
        {res.ok && <p className="subtle">Sources : {res.data.sources.join(", ")}.</p>}
      </PageHeader>

      {!res.ok ? (
        <Empty title="Impossible de charger les vérifications">{res.error}</Empty>
      ) : res.data.articles.length === 0 ? (
        <Empty title="Aucune vérification">Aucun article de fact-checking sur cette période. Les sources sont lues à chaque mise à jour des articles.</Empty>
      ) : (
        <FactCheckArticles articles={res.data.articles} withDescription />
      )}
    </Page>
  );
}
