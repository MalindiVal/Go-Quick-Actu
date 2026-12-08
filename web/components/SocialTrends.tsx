import Link from "next/link";
import type { SocialPlatform } from "@/lib/api";
import { synthesisHref } from "@/lib/format";

// Tendances hors presse (recherches Google, Reddit), chacune avec sa
// couverture par la presse : un sujet absent des médias est signalé.
export function SocialTrends({ platforms, pressHours }: { platforms: SocialPlatform[]; pressHours: number }) {
  const shown = platforms.filter((p) => p.available || p.reason);
  const live = shown.filter((p) => p.available && p.items.length > 0);
  const off = shown.filter((p) => !p.available || p.items.length === 0);

  return (
    <>
      {live.length > 0 && (
        <div className="social-grid">
          {live.map((p) => (
            <section key={p.id} className="card social-card" aria-labelledby={"pf-" + p.id}>
              <h3 id={"pf-" + p.id} className="section-title" style={{ fontSize: 19, marginBottom: 6 }}>
                {p.label}
              </h3>
              {p.items.map((it, i) => (
                <div key={i} className="social-item">
                  {it.url ? (
                    <a href={it.url} className="social-item__title" target="_blank" rel="noopener noreferrer">
                      {it.title}
                    </a>
                  ) : (
                    <span className="social-item__title">{it.title}</span>
                  )}
                  <div className="social-item__meta">
                    {it.community && <span>{it.community}</span>}
                    {it.traffic && <span>{it.traffic}</span>}
                    {it.comments ? <span>{it.comments} commentaires</span> : null}
                    {it.press ? (
                      <Link href={synthesisHref(it.press.keyword)} className="press-badge press-badge--yes">
                        Dans la presse : {it.press.articles} article{it.press.articles > 1 ? "s" : ""}, {it.press.sources} source
                        {it.press.sources > 1 ? "s" : ""} →
                      </Link>
                    ) : (
                      <span className="press-badge press-badge--no">Absent de la presse ({pressHours} h)</span>
                    )}
                  </div>
                </div>
              ))}
            </section>
          ))}
        </div>
      )}
      {off.length > 0 && (
        <ul className="note note--sand" style={{ listStyle: "none", display: "flex", flexDirection: "column", gap: 6 }}>
          {off.map((p) => (
            <li key={p.id}>
              <strong>{p.label}</strong> : {p.reason ?? "aucune tendance pour le moment."}
            </li>
          ))}
        </ul>
      )}
    </>
  );
}
