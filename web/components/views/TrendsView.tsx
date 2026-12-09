"use client";

import { useSocialTrends, useTrending } from "@/hooks";
import { formatShort } from "@/lib/format";
import { ListSkeleton } from "@/components/ui/skeletons/ListSkeleton";
import { SocialTrends } from "@/components/SocialTrends";
import { TrendList } from "@/components/Trends";
import { ChipNav, Empty } from "@/components/ui";
import { Page, PageHeader, Section, Stack } from "@/components/layout";

const PERIODS = [
  { hours: 6, label: "6 h" },
  { hours: 24, label: "24 h" },
  { hours: 72, label: "3 jours" },
  { hours: 168, label: "7 jours" },
];

export function TrendsView({ heures }: { heures?: string }) {
  const hours = PERIODS.find((p) => String(p.hours) === heures)?.hours ?? 24;
  const press = useTrending(hours, 25);
  const social = useSocialTrends();

  return (
    <Page busy={press.loading && !press.data}>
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

      {press.data ? (
        press.data.trends.length === 0 ? (
          <Empty title="Aucune tendance">Aucun sujet n&apos;est repris par au moins deux sources sur cette période.</Empty>
        ) : (
          <Stack as="section" gap={8}>
            <p className="subtle">
              Du {formatShort(press.data.from)} au {formatShort(press.data.to)}, comparé aux {press.data.compared_to}.
            </p>
            <TrendList trends={press.data.trends} />
          </Stack>
        )
      ) : press.loading ? (
        <ListSkeleton rows={8} />
      ) : (
        <Empty title="Impossible de charger les tendances">{press.error}</Empty>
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
        {social.data ? (
          <SocialTrends platforms={social.data.platforms} pressHours={social.data.press_window_hours} />
        ) : social.loading ? (
          <ListSkeleton rows={4} h={160} />
        ) : (
          <Empty title="Impossible de charger les tendances des réseaux">{social.error}</Empty>
        )}
      </Section>
    </Page>
  );
}
