"use client";

import Link from "next/link";
import { useSources } from "@/hooks";
import type { Source, SourceKind } from "@/lib/api/types";
import { KINDS, topicHref } from "@/lib/format";
import { ListSkeleton } from "@/components/ui/skeletons/ListSkeleton";
import { Empty, KindTag, SourceName } from "@/components/ui";
import { Page, PageHeader, Section } from "@/components/layout";

export function SourcesView() {
  const { data, error, loading } = useSources();
  const list = data ? groups(data.sources) : [];

  return (
    <Page busy={loading && !data}>
      <PageHeader
        title={data ? `Les ${data.sources.length} sources` : "Les sources"}
        lede={
          (list.length ? sentence(list.map((g) => g.phrase)) + " " : "") +
          "Les titres et partis qui ne publient pas de flux RSS accessible ne peuvent pas être suivis."
        }
        maxWidth={760}
      >
        {data && <div className="note note--sand">{data.note}</div>}
      </PageHeader>

      {data ? (
        list.map((g) => (
          <Section key={g.id} id={"g-" + g.id} title={`${g.title} · ${g.list.length}`}>
            <div className="table-wrap card">
              <table className="source-table">
                <thead>
                  <tr>
                    <th scope="col">Source</th>
                    <th scope="col">{g.specialized ? "Spécialité" : "Type"}</th>
                    <th scope="col">Orientation indicative</th>
                  </tr>
                </thead>
                <tbody>
                  {g.list.map((s) => (
                    <tr key={s.name}>
                      <td style={{ fontWeight: 600 }}>
                        <SourceName name={s.name} size={20} />
                      </td>
                      <td>
                        {g.specialized && s.specialty ? (
                          <Link href={topicHref(s.specialty)} className="tag tag--media" style={{ textDecoration: "none" }}>
                            {s.specialty}
                          </Link>
                        ) : (
                          <KindTag kind={s.type} />
                        )}
                      </td>
                      <td className="muted">{s.political_leaning}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </Section>
        ))
      ) : loading ? (
        <ListSkeleton rows={8} h={44} />
      ) : (
        <Empty title="Impossible de charger les sources">{error}</Empty>
      )}
    </Page>
  );
}

// Titre de section et libellé dans l'introduction de chaque type de source
// autre que media. Le type Record oblige à compléter cette table quand un
// type est ajouté : la page suit alors toute seule.
const KIND_GROUP: Record<Exclude<SourceKind, "media">, { title: string; phrase: string }> = {
  official: { title: "Institutions", phrase: "institutions" },
  ngo: { title: "Associations et ONG", phrase: "associations et ONG" },
  social: { title: "Réseaux sociaux", phrase: "réseaux sociaux" },
  party: { title: "Partis politiques", phrase: "partis politiques" },
};

// Groupes affichés, dans l'ordre, calculés à partir de la liste renvoyée par
// l'API : une source ajoutée dans sources.json apparaît sans toucher à la page,
// et un groupe vide n'est ni affiché ni cité dans l'introduction.
function groups(sources: Source[]) {
  const media = sources.filter((s) => s.type === "media");
  const specialized = media.filter((s) => s.specialty).sort((a, b) => a.specialty!.localeCompare(b.specialty!, "fr"));
  return [
    { id: "media", title: "Médias généralistes", phrase: "médias généralistes", specialized: false, list: media.filter((s) => !s.specialty && !s.investigative && !s.video && !s.factcheck) },
    { id: "investigative", title: "Presse d'investigation", phrase: "presse d'investigation", specialized: false, list: media.filter((s) => s.investigative) },
    { id: "factcheck", title: "Fact-checking", phrase: "fact-checking", specialized: false, list: media.filter((s) => s.factcheck) },
    { id: "video", title: "Chaînes vidéo (YouTube)", phrase: "chaînes vidéo", specialized: false, list: media.filter((s) => s.video) },
    { id: "specialized", title: "Presse spécialisée", phrase: "presse spécialisée", specialized: true, list: specialized },
    ...KINDS.filter((k): k is Exclude<SourceKind, "media"> => k !== "media").map((k) => ({
      id: k,
      ...KIND_GROUP[k],
      specialized: false,
      list: sources.filter((s) => s.type === k),
    })),
  ].filter((g) => g.list.length > 0);
}

// « a, b et c. », avec une majuscule.
function sentence(parts: string[]): string {
  const text = parts.length > 1 ? parts.slice(0, -1).join(", ") + " et " + parts[parts.length - 1] : parts[0];
  return text.charAt(0).toUpperCase() + text.slice(1) + ".";
}
