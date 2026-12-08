import type { Metadata } from "next";
import Link from "next/link";
import { api } from "@/lib/api";
import { formatShort, topicHref } from "@/lib/format";
import { Stories } from "@/components/Stories";
import { ChipNav, Empty } from "@/components/ui";
import { AsideColumn, Columns, MainColumn, Page, PageHeader } from "@/components/layout";

type Props = { params: Promise<{ topic: string }>; searchParams: Promise<{ hours?: string }> };

const PERIODS = [
  { hours: 24, label: "24 h" },
  { hours: 72, label: "3 jours" },
  { hours: 168, label: "7 jours" },
];

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  return { title: decodeURIComponent((await params).topic) };
}

export default async function TopicPage({ params, searchParams }: Props) {
  const topic = decodeURIComponent((await params).topic);
  const requested = Number((await searchParams).hours);
  const hours = PERIODS.some((p) => p.hours === requested) ? requested : 24;
  const res = await api.syntheses.byTopic(topic, hours);

  return (
    <Page>
      <PageHeader
        kicker={<Link href="/types">Types d&apos;actualité</Link>}
        title={res.ok ? res.data.topic : topic}
        aside={
          <ChipNav
            label="Période"
            variant="tabs"
            items={PERIODS.map((p) => ({ href: `${topicHref(topic)}?hours=${p.hours}`, label: p.label, current: p.hours === hours }))}
          />
        }
      />

      {res.ok ? (
        <>
          <Columns as="section">
            <MainColumn gap={10}>
              <h2 className="eyebrow section__eyebrow">L&apos;essentiel</h2>
              <p className="lede">{res.data.overview}</p>
            </MainColumn>
            <AsideColumn as="div" className="subtle meta-column">
              <div>
                <strong style={{ color: "var(--ink)" }}>{res.data.articles_count}</strong> contenus analysés
              </div>
              <div>Depuis le {formatShort(res.data.period_start)}</div>
            </AsideColumn>
          </Columns>
          <Stories stories={res.data.stories} />
        </>
      ) : res.status === 404 ? (
        <Empty title="Rien sur cette période" action={{ href: `${topicHref(topic)}?hours=168`, label: "Voir les 7 derniers jours" }}>
          {res.error}
        </Empty>
      ) : (
        <Empty title="La synthèse n'a pas pu être générée" action={{ href: "/types", label: "Tous les types" }}>
          {res.error}
        </Empty>
      )}
    </Page>
  );
}
