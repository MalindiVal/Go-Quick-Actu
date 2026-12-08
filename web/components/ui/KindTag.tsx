import type { SourceKind } from "@/lib/api";
import { KIND_LABEL } from "@/lib/format";

export function KindTag({ kind }: { kind?: SourceKind }) {
  if (!kind) return null;
  return <span className={"tag tag--" + kind}>{KIND_LABEL[kind].tag}</span>;
}
