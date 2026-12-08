import Link from "next/link";
import type { SourceKind } from "@/lib/api";
import { KINDS, KIND_LABEL } from "@/lib/format";

export function Meter({ level }: { level: number }) {
  return (
    <div className="meter" aria-hidden="true">
      {[1, 2, 3, 4, 5].map((i) => (
        <span key={i} className={i <= level ? "on" : undefined} />
      ))}
    </div>
  );
}

export function CoverageBar({ counts, thin }: { counts: Record<SourceKind, number>; thin?: boolean }) {
  return (
    <div className={thin ? "coverage coverage--thin" : "coverage"} aria-hidden="true">
      {KINDS.filter((k) => counts[k] > 0).map((k) => (
        <span key={k} className={"k-" + k} style={{ flex: counts[k] }} />
      ))}
    </div>
  );
}

export function CoverageLegend({ counts }: { counts: Record<SourceKind, number> }) {
  return (
    <div className="legend">
      {KINDS.map((k) => (
        <div key={k}>
          <i className={"k-" + k} />
          {KIND_LABEL[k].tag} · {counts[k]}
        </div>
      ))}
    </div>
  );
}

export function KindTag({ kind }: { kind?: SourceKind }) {
  if (!kind) return null;
  return <span className={"tag tag--" + kind}>{KIND_LABEL[kind].tag}</span>;
}

export function Empty({ title, children, action }: { title: string; children?: React.ReactNode; action?: { href: string; label: string } }) {
  return (
    <div className="card empty">
      <h2 className="section-title">{title}</h2>
      {children && <p>{children}</p>}
      {action && (
        <Link href={action.href} className="btn">
          {action.label}
        </Link>
      )}
    </div>
  );
}

export function Skeleton({ h, w = "100%" }: { h: number; w?: string | number }) {
  return <div className="skeleton" style={{ height: h, width: w }} />;
}
