import type { SourceKind } from "@/lib/api";
import { KINDS } from "@/lib/format";

// Barre de couverture : part de chaque type de source.
export function CoverageBar({ counts, thin }: { counts: Record<SourceKind, number>; thin?: boolean }) {
  return (
    <div className={thin ? "coverage coverage--thin" : "coverage"} aria-hidden="true">
      {KINDS.filter((k) => counts[k] > 0).map((k) => (
        <span key={k} className={"k-" + k} style={{ flex: counts[k] }} />
      ))}
    </div>
  );
}
