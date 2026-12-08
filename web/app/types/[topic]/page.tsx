import type { Metadata } from "next";
import Link from "next/link";
import { getTopicSynthesis } from "@/lib/api";
import { formatShort, topicHref } from "@/lib/format";
import { Stories } from "@/components/Stories";
import { Empty } from "@/components/ui";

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
  const res = await getTopicSynthesis(topic, hours);

  return (
    <main className="page">
      <section className="divider" style={{ display: "flex", flexWrap: "wrap", alignItems: "flex-end", gap: "20px 32px" }}>
        <div style={{ flex: "1 1 360px" }}>
          <div className="kicker" style={{ marginBottom: 6 }}>
            <Link href="/types">Types d&apos;actualité</Link>
          </div>
          <h1 className="title-xl">{res.ok ? res.data.topic : topic}</h1>
        </div>
        <nav aria-label="Période" className="tabs">
          {PERIODS.map((p) => (
            <Link
              key={p.hours}
              href={`${topicHref(topic)}?hours=${p.hours}`}
              className="tab"
              aria-current={p.hours === hours ? "page" : undefined}
            >
              {p.label}
            </Link>
          ))}
        </nav>
      </section>

      {res.ok ? (
        <>
          <section className="two-col">
            <div className="two-col__main" style={{ gap: 10 }}>
              <h2 className="eyebrow" style={{ color: "var(--ink)" }}>
                L&apos;essentiel
              </h2>
              <p className="lede">{res.data.overview}</p>
            </div>
            <div className="two-col__aside subtle" style={{ gap: 8, paddingTop: 24 }}>
              <div>
                <strong style={{ color: "var(--ink)" }}>{res.data.articles_count}</strong> contenus analysés
              </div>
              <div>Depuis le {formatShort(res.data.period_start)}</div>
            </div>
          </section>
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
    </main>
  );
}
