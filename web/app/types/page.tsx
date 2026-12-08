import type { Metadata } from "next";
import Link from "next/link";
import { getTopics } from "@/lib/api";
import { topicHref } from "@/lib/format";
import { Empty } from "@/components/ui";

// Rendue à la demande : au build, l'API n'est pas forcément joignable.
export const dynamic = "force-dynamic";

export const metadata: Metadata = { title: "Types d'actualité" };

export default async function TypesPage() {
  const res = await getTopics();
  return (
    <main className="page">
      <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
        <h1 className="title-xl">Explorer par type</h1>
        <p className="lede muted">Les principaux événements d&apos;un type d&apos;actualité, classés par importance.</p>
      </div>
      {res.ok ? (
        <div className="grid-notable">
          {res.data.topics.map((t) => (
            <Link key={t} href={topicHref(t)} className="card" style={{ padding: "20px 22px", textDecoration: "none", color: "var(--ink)" }}>
              <span className="section-title">{t}</span>
              <span className="subtle" style={{ display: "block", marginTop: 6 }}>
                Dernières 24 h →
              </span>
            </Link>
          ))}
        </div>
      ) : (
        <Empty title="Impossible de charger les types">{res.error}</Empty>
      )}
    </main>
  );
}
