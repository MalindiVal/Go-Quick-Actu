import type { Metadata } from "next";
import Link from "next/link";
import { getSocialTrending, getTrending } from "@/lib/api";
import { formatShort } from "@/lib/format";
import { TrendList } from "@/components/Trends";
import { SocialTrends } from "@/components/SocialTrends";
import { Empty } from "@/components/ui";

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
  const [res, social] = await Promise.all([getTrending(hours, 25), getSocialTrending()]);

  return (
    <main className="page">
      <section className="divider" style={{ display: "flex", flexWrap: "wrap", alignItems: "flex-end", gap: "20px 32px" }}>
        <div style={{ flex: "1 1 360px", display: "flex", flexDirection: "column", gap: 12 }}>
          <h1 className="title-xl">Sujets tendances</h1>
          <p className="lede muted">
            Les sujets dont parlent plusieurs sources à la fois, plus que d&apos;habitude. Chacun mène à sa synthèse multi-sources.
          </p>
        </div>
        <nav aria-label="Période" className="chips">
          {PERIODS.map((p) => (
            <Link key={p.hours} href={"/tendances?heures=" + p.hours} className="chip" aria-current={p.hours === hours ? "page" : undefined}>
              {p.label}
            </Link>
          ))}
        </nav>
      </section>

      {!res.ok ? (
        <Empty title="Impossible de charger les tendances">{res.error}</Empty>
      ) : res.data.trends.length === 0 ? (
        <Empty title="Aucune tendance">Aucun sujet n&apos;est repris par au moins deux sources sur cette période.</Empty>
      ) : (
        <section style={{ display: "flex", flexDirection: "column", gap: 8 }}>
          <p className="subtle">
            Du {formatShort(res.data.from)} au {formatShort(res.data.to)}, comparé aux {res.data.compared_to}.
          </p>
          <TrendList trends={res.data.trends} />
        </section>
      )}

      <section aria-labelledby="reseaux" style={{ display: "flex", flexDirection: "column", gap: 16, borderTop: "1px solid #ddd6c8", paddingTop: 28 }}>
        <div style={{ display: "flex", flexDirection: "column", gap: 8, maxWidth: 760 }}>
          <h2 id="reseaux" className="title-l" style={{ fontSize: 28 }}>
            Sur les réseaux et les moteurs de recherche
          </h2>
          <p className="muted">
            Ce qui monte en dehors de la presse, en ce moment. Chaque sujet est rapproché des articles des dernières 48 h : un sujet
            « absent de la presse » circule sans être (encore) couvert par les médias suivis.
          </p>
        </div>
        {social.ok ? (
          <SocialTrends platforms={social.data.platforms} pressHours={social.data.press_window_hours} />
        ) : (
          <Empty title="Impossible de charger les tendances des réseaux">{social.error}</Empty>
        )}
      </section>
    </main>
  );
}
