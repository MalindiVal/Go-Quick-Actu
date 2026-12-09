import type { SourceKind } from "@/lib/api";
import { KINDS, KIND_LABEL } from "@/lib/format";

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
