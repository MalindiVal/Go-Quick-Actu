"use client";

import Link from "next/link";
import { useCountries } from "@/hooks";
import { countryHref, flag } from "@/lib/format";
import { GridSkeleton } from "@/components/ui/skeletons/GridSkeleton";
import { Empty } from "@/components/ui";
import { Page, PageHeader } from "@/components/layout";

export function CountriesView() {
  const { data, error, loading } = useCountries(168);

  return (
    <Page busy={loading && !data}>
      <PageHeader
        title="Explorer par pays"
        lede="Les pays dont parle l'actualité des 7 derniers jours, du plus au moins couvert. L'IA indique pour chaque contenu les pays qu'il concerne."
      />
      {data ? (
        data.countries.length > 0 ? (
          <div className="grid-notable">
            {data.countries.map((c) => (
              <Link key={c.code} href={countryHref(c.code)} className="card country-card">
                <span className="country-card__flag" aria-hidden="true">
                  {flag(c.code)}
                </span>
                <span className="section-title">{c.name}</span>
                <span className="subtle">
                  {c.articles} contenu{c.articles > 1 ? "s" : ""}
                </span>
              </Link>
            ))}
          </div>
        ) : (
          <Empty title="Aucun pays pour l'instant">Les pays sont indiqués pour les contenus analysés depuis l&apos;ajout de cette fonction : ils apparaîtront après la prochaine agrégation.</Empty>
        )
      ) : loading ? (
        <GridSkeleton cards={12} h={110} min={220} />
      ) : (
        <Empty title="Impossible de charger les pays">{error}</Empty>
      )}
    </Page>
  );
}
