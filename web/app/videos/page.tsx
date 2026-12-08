import type { Metadata } from "next";
import Link from "next/link";
import { getVideos } from "@/lib/api";
import { formatShort, synthesisHref } from "@/lib/format";
import { VideoPlayer } from "@/components/VideoPlayer";
import { Empty } from "@/components/ui";

export const metadata: Metadata = { title: "Vidéos" };

const PERIODS = [
  { hours: 24, label: "24 h" },
  { hours: 48, label: "48 h" },
  { hours: 168, label: "7 jours" },
];

type Props = { searchParams: Promise<{ heures?: string; chaine?: string }> };

export default async function VideosPage({ searchParams }: Props) {
  const sp = await searchParams;
  const hours = PERIODS.find((p) => String(p.hours) === sp.heures)?.hours ?? 48;
  const res = await getVideos(hours, 60);
  const channel = res.ok && sp.chaine && res.data.channels.includes(sp.chaine) ? sp.chaine : undefined;
  const videos = res.ok ? res.data.videos.filter((v) => !channel || v.source === channel) : [];
  const href = (h: number, c?: string) => "/videos?" + new URLSearchParams({ heures: String(h), ...(c ? { chaine: c } : {}) }).toString();

  return (
    <main className="page">
      <section className="divider" style={{ display: "flex", flexWrap: "wrap", alignItems: "flex-end", gap: "20px 32px" }}>
        <div style={{ flex: "1 1 360px", display: "flex", flexDirection: "column", gap: 12 }}>
          <h1 className="title-xl">Vidéos</h1>
          <p className="lede muted">
            Les dernières vidéos des chaînes YouTube d&apos;information suivies, classées par l&apos;IA comme les articles. La vidéo ne se
            charge depuis YouTube qu&apos;au moment où tu la lances.
          </p>
        </div>
        <nav aria-label="Période" className="chips">
          {PERIODS.map((p) => (
            <Link key={p.hours} href={href(p.hours, channel)} className="chip" aria-current={p.hours === hours ? "page" : undefined}>
              {p.label}
            </Link>
          ))}
        </nav>
      </section>

      {res.ok && res.data.channels.length > 1 && (
        <nav aria-label="Chaîne" className="chips">
          <Link href={href(hours)} className="chip" aria-current={!channel ? "page" : undefined}>
            Toutes les chaînes
          </Link>
          {res.data.channels.map((c) => (
            <Link key={c} href={href(hours, c)} className="chip" aria-current={c === channel ? "page" : undefined}>
              {c}
            </Link>
          ))}
        </nav>
      )}

      {!res.ok ? (
        <Empty title="Impossible de charger les vidéos">{res.error}</Empty>
      ) : videos.length === 0 ? (
        <Empty title="Aucune vidéo">Aucune vidéo publiée sur cette période. Les chaînes sont lues à chaque mise à jour des articles.</Empty>
      ) : (
        <div className="video-grid">
          {videos.map((v) => (
            <article key={v.link} className="video-card">
              <VideoPlayer link={v.link} title={v.title} image={v.image} />
              <div className="video-card__meta subtle">
                {v.source} · {formatShort(v.published_at)}
                {v.topics.length > 0 && <> · {v.topics.slice(0, 2).join(", ")}</>}
              </div>
              <h2 className="video-card__title">
                <a href={v.link} target="_blank" rel="noreferrer">
                  {v.title}
                </a>
              </h2>
              {v.keywords.length > 0 && (
                <div className="chips">
                  {v.keywords.slice(0, 3).map((k) => (
                    <Link key={k} href={synthesisHref(k)} className="chip chip--small">
                      {k}
                    </Link>
                  ))}
                </div>
              )}
            </article>
          ))}
        </div>
      )}
    </main>
  );
}
