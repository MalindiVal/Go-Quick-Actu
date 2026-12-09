"use client";

import Link from "next/link";
import { useTopics } from "@/hooks";
import { topicHref } from "@/lib/format";
import { GridSkeleton } from "@/components/ui/skeletons/GridSkeleton";
import { Empty } from "@/components/ui";
import { Page, PageHeader } from "@/components/layout";

export function TypesView() {
  const { data, error, loading } = useTopics();

  return (
    <Page busy={loading && !data}>
      <PageHeader title="Explorer par type" lede="Les principaux événements d'un type d'actualité, classés par importance." />
      {data ? (
        <div className="grid-notable">
          {data.topics.map((t) => (
            <Link key={t} href={topicHref(t)} className="card" style={{ padding: "20px 22px", textDecoration: "none", color: "var(--ink)" }}>
              <span className="section-title">{t}</span>
              <span className="subtle" style={{ display: "block", marginTop: 6 }}>
                Dernières 24 h →
              </span>
            </Link>
          ))}
        </div>
      ) : loading ? (
        <GridSkeleton cards={15} h={84} min={220} />
      ) : (
        <Empty title="Impossible de charger les types">{error}</Empty>
      )}
    </Page>
  );
}
