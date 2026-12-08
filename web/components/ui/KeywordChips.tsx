import { synthesisHref } from "@/lib/format";
import { ChipNav } from "./ChipNav";

// Mots-clés menant chacun à sa synthèse multi-sources.
export function KeywordChips({ keywords, small = true, label }: { keywords: string[]; small?: boolean; label?: string }) {
  if (keywords.length === 0) return null;
  return <ChipNav label={label} small={small} items={keywords.map((k) => ({ href: synthesisHref(k), label: k }))} />;
}
