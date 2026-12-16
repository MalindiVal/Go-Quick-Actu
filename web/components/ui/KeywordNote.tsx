import type { KeywordDefinition } from "@/lib/api/types";

// Catégorie et définition d'un mot-clé, avec sa source. Rien tant qu'il
// n'est pas défini.
export function KeywordNote({ info, className }: { info?: KeywordDefinition; className?: string }) {
  if (!info?.category && !info?.definition) return null;
  return (
    <p className={"keyword-note" + (className ? " " + className : "")}>
      {info.category && <span className="tag tag--keyword">{info.category}</span>} {info.definition}
      {info.definition && info.definition_url && (
        <>
          {" "}
          <a href={info.definition_url} target="_blank" rel="noreferrer">
            Wikipédia
          </a>
        </>
      )}
    </p>
  );
}
