import type { Metadata } from "next";
import { api } from "@/lib/api";
import { formatShort } from "@/lib/format";
import { TrendList } from "@/components/Trends";
import { SocialTrends } from "@/components/SocialTrends";
import { ChipNav, Empty } from "@/components/ui";
import { Page, PageHeader, Section, Stack } from "@/components/layout";

export const metadata: Metadata = { title: "Sujets tendances" };

const PERIODS = [
  { hours: 6, label: "6 h" },
  { hours: 24, label: "24 h" },
  { hours: 72, label: "3 jours" },
  { hours: 168, label: "7 jours" },
];

type Props = { searchParams: Promise<{ heures?: string }> };

export default async function TrendsPage({ searchParams }: Props) {
  const sp = await searchParams;
  const hours = PERIODS.find((p) => String(p.hours) === sp.heures)?.hours ?? 24;
  const [res, social] = await Promise.all([api.trending.press(hours, 25), api.trending.social()]);

  return (
    <Page>
      <PageHeader
        title="Sujets tendances"
        lede="Les sujets dont parlent plusieurs sources à la fois, plus que d'habitude. Chacun mène à sa synthèse multi-sources."
        aside={
          <ChipNav
            label="Période"
            items={PERIODS.map((p) => ({ href: "/tendances?heures=" + p.hours, label: p.label, current: p.hours === hours }))}
          />
        }
      />

      {!res.ok ? (
        <Empty title="Impossible de charger les tendances">{res.error}</Empty>
      ) : res.data.trends.length === 0 ? (
        <Empty title="Aucune tendance">Aucun sujet n&apos;est repris par au moins deux sources sur cette période.</Empty>
      ) : (
        <Stack as="section" gap={8}>
          <p className="subtle">
            Du {formatShort(res.data.from)} au {formatShort(res.data.to)}, comparé aux {res.data.compared_to}.
          </p>
          <TrendList trends={res.data.trends} />
        </Stack>
      )}

      <Section
        id="reseaux"
        title="Sur les réseaux et les moteurs de recherche"
        titleVariant="large"
        divided
        gap={16}
        headerMaxWidth={760}
        lede="Ce qui monte en dehors de la presse, en ce moment. Chaque sujet est rapproché des articles des dernières 48 h : un sujet « absent de la presse » circule sans être (encore) couvert par les médias suivis."
      >
        {social.ok ? (
          <SocialTrends platforms={social.data.platforms} pressHours={social.data.press_window_hours} />
        ) : (
          <Empty title="Impossible de charger les tendances des réseaux">{social.error}</Empty>
        )}
      </Section>
    </Page>
  );
}
