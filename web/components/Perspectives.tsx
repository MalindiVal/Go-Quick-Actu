"use client";

import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import type { SourceKind } from "@/lib/api";
import { KINDS, KIND_LABEL, KIND_WARNING } from "@/lib/format";
import { KindTag, SourceLogo } from "./ui";

export type PerspectiveItem = {
  source: string;
  kind?: SourceKind;
  leaning?: string;
  viewpoint: string;
  axis: number | null;
  link?: string;
};

const KIND_COLOR: Record<SourceKind, string> = {
  media: "var(--media)",
  official: "var(--official)",
  social: "var(--social)",
  party: "var(--party)",
  ngo: "var(--ngo)",
};

const short = (name: string) =>
  name.replace(/^La France insoumise$/, "LFI").replace(/^Les Républicains$/, "LR").replace(/^Parti socialiste$/, "PS");

// Angles de chaque source : filtres par type de source, et frise
// gauche–droite qui met en valeur la carte d'une source.
export function Perspectives({ items }: { items: PerspectiveItem[] }) {
  const [filter, setFilter] = useState<SourceKind | "all">("all");
  const [selected, setSelected] = useState<string | null>(null);

  const visible = items.filter((i) => filter === "all" || i.kind === filter);
  const onAxis = items.filter((i) => i.axis !== null).sort((a, b) => a.axis! - b.axis!);
  const kinds = KINDS.filter((k) => items.some((i) => i.kind === k));

  const pick = (source: string) => {
    setFilter("all");
    setSelected((cur) => (cur === source ? null : source));
    requestAnimationFrame(() => document.getElementById(cardId(source))?.scrollIntoView({ behavior: "smooth", block: "nearest" }));
  };

  return (
    <>
      <section aria-labelledby="angles" style={{ display: "flex", flexDirection: "column", gap: 20 }}>
        <div style={{ display: "flex", flexWrap: "wrap", alignItems: "baseline", gap: "12px 24px" }}>
          <h2 id="angles" className="title-l">
            Comment chaque source en parle
          </h2>
          {kinds.length > 1 && (
            <div role="group" aria-label="Filtrer par type de source" className="chips chips--scroll" style={{ marginLeft: "auto" }}>
              <FilterChip on={filter === "all"} onClick={() => setFilter("all")}>
                Toutes · {items.length}
              </FilterChip>
              {kinds.map((k) => (
                <FilterChip key={k} on={filter === k} onClick={() => setFilter(k)}>
                  {cap(KIND_LABEL[k].many)} · {items.filter((i) => i.kind === k).length}
                </FilterChip>
              ))}
            </div>
          )}
        </div>
        <div className="perspectives">
          {visible.map((p) => {
            const color = p.kind ? KIND_COLOR[p.kind] : "var(--line-strong)";
            const cls = ["card", "perspective", selected === p.source && "is-selected", selected && selected !== p.source && "is-dim"]
              .filter(Boolean)
              .join(" ");
            return (
              <article key={p.source} id={cardId(p.source)} className={cls} style={{ borderTopColor: color, ["--sel" as string]: color }}>
                <div style={{ display: "flex", alignItems: "flex-start", gap: 10 }}>
                  <SourceLogo name={p.source} size={28} />
                  <div style={{ flex: 1, minWidth: 0 }}>
                    <h3>{p.source}</h3>
                    {p.leaning && <div className="subtle" style={{ fontSize: 12 }}>{p.leaning}</div>}
                  </div>
                  <KindTag kind={p.kind} />
                </div>
                <p>{p.viewpoint}</p>
                {p.kind && KIND_WARNING[p.kind] && <div className="note note--warn">{KIND_WARNING[p.kind]}</div>}
                {p.link && (
                  <a href={p.link} target="_blank" rel="noreferrer" className="link-arrow" style={{ marginTop: "auto" }}>
                    Lire le contenu original →
                  </a>
                )}
              </article>
            );
          })}
        </div>
      </section>

      {onAxis.length > 1 && (
        <AxisPortal>
          <section aria-labelledby="axe" className="card aside-card">
            <h2 id="axe">Orientation des sources</h2>
            <p className="subtle" style={{ fontSize: 12, margin: "-8px 0 16px" }}>
              Orientation indicative, médias et partis. Cliquez pour voir l&apos;angle.
            </p>
            <div className="axis">
              <div className="axis__line" />
              <div className="axis__mid" />
              {onAxis.map((p, i) => (
                <button
                  key={p.source}
                  type="button"
                  className={"axis__point " + (i % 2 === 0 ? "up" : "down")}
                  style={{ left: p.axis + "%", color: p.kind ? KIND_COLOR[p.kind] : undefined }}
                  aria-pressed={selected === p.source}
                  aria-label={p.source}
                  onClick={() => pick(p.source)}
                >
                  <span className="axis__dot" style={{ background: "currentColor" }} />
                  <span style={{ color: "var(--ink)" }}>{short(p.source)}</span>
                </button>
              ))}
            </div>
            <div className="axis__labels">
              <span>Gauche</span>
              <span>Centre</span>
              <span>Droite</span>
            </div>
          </section>
        </AxisPortal>
      )}
    </>
  );
}

function FilterChip({ on, onClick, children }: { on: boolean; onClick: () => void; children: React.ReactNode }) {
  return (
    <button type="button" className="chip" aria-pressed={on} onClick={onClick} style={{ minHeight: 36, fontSize: 13 }}>
      {children}
    </button>
  );
}

const cap = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);
const cardId = (source: string) => "angle-" + source.toLowerCase().replace(/[^a-z0-9]+/g, "-");

// La frise s'affiche dans la colonne de droite (#axis-slot) tout en
// partageant l'état des cartes.
function AxisPortal({ children }: { children: React.ReactNode }) {
  const [slot, setSlot] = useState<HTMLElement | null>(null);
  useEffect(() => setSlot(document.getElementById("axis-slot")), []);
  return slot ? createPortal(children, slot) : null;
}
