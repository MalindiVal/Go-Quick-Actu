"use client";

import Link from "next/link";
import { useCountrySynthesis } from "@/hooks";
import { countryHref, formatShort } from "@/lib/format";
import { StoriesSkeleton } from "@/components/ui/skeletons/StoriesSkeleton";
import { Stories } from "@/components/Stories";
import { ChipNav, Empty } from "@/components/ui";
import { AsideColumn, Columns, MainColumn, Page, PageHeader } from "@/components/layout";

const PERIODS = [
  { hours: 24, label: "24 h" },
  { hours: 72, label: "3 jours" },
  { hours: 168, label: "7 jours" },
];

export function CountryView({ code, hours: requested }: { code: string; hours?: string }) {
  const hours = PERIODS.find((p) => String(p.hours) === requested)?.hours ?? 24;
  const { data, error, status, loading } = useCountrySynthesis(code, hours);
  const href = countryHref(code);

  return (
    <Page busy={loading && !data}>
      <PageHeader
        kicker={<Link href="/pays">Pays</Link>}
        title={data ? data.country.name : code.toUpperCase()}
        aside={
          <ChipNav
            label="Période"
            variant="tabs"
            items={PERIODS.map((p) => ({ href: `${href}?hours=${p.hours}`, label: p.label, current: p.hours === hours }))}
          />
        }
      />

      {data ? (
        <>
          <Columns as="section">
            <MainColumn gap={10}>
              <h2 className="eyebrow section__eyebrow">L&apos;essentiel</h2>
              <p className="lede">{data.overview}</p>
            </MainColumn>
            <AsideColumn as="div" className="subtle meta-column">
              <div>
                <strong style={{ color: "var(--ink)" }}>{data.articles_count}</strong> contenus analysés
              </div>
              <div>Depuis le {formatShort(data.period_start)}</div>
            </AsideColumn>
          </Columns>
          <Stories stories={data.stories} />
        </>
      ) : loading ? (
        <StoriesSkeleton />
      ) : status === 404 ? (
        <Empty title="Rien sur cette période" action={{ href: `${href}?hours=168`, label: "Voir les 7 derniers jours" }}>
          {error}
        </Empty>
      ) : status === 400 ? (
        <Empty title="Pays inconnu" action={{ href: "/pays", label: "Tous les pays" }}>
          {error}
        </Empty>
      ) : (
        <Empty title="La synthèse n'a pas pu être générée" action={{ href: "/pays", label: "Tous les pays" }}>
          {error}
        </Empty>
      )}
    </Page>
  );
}
