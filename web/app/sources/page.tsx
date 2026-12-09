import type { Metadata } from "next";
import Link from "next/link";
import { api, type Source } from "@/lib/api";
import { KINDS, KIND_LABEL, topicHref } from "@/lib/format";
import { Empty, KindTag } from "@/components/ui";
import { Page, PageHeader, Section } from "@/components/layout";

// Rendue à la demande : au build, l'API n'est pas forcément joignable.
export const dynamic = "force-dynamic";

export const metadata: Metadata = { title: "Sources" };

export default async function SourcesPage() {
  const res = await api.sources.getAll();
  if (!res.ok)
    return (
      <Page>
        <Empty title="Impossible de charger les sources">{res.error}</Empty>
      </Page>
    );

  const { sources, note } = res.data;
  return (
    <Page>
      <PageHeader
        title={`Les ${sources.length} sources`}
        lede="Médias généralistes, presse d'investigation, fact-checking, chaînes vidéo, presse spécialisée, institutions, réseaux sociaux et partis politiques. Les titres et partis qui ne publient pas de flux RSS accessible ne peuvent pas être suivis."
        maxWidth={760}
      >
        <div className="note note--sand">{note}</div>
      </PageHeader>
      {groups(sources).map((g) => (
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
                    <td style={{ fontWeight: 600 }}>{s.name}</td>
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
      ))}
    </Page>
  );
}

// Médias généralistes, presse d'investigation, chaînes vidéo, presse spécialisée (triée
// par spécialité), puis les autres types de source.
function groups(sources: Source[]) {
  const media = sources.filter((s) => s.type === "media");
  const specialized = media.filter((s) => s.specialty).sort((a, b) => a.specialty!.localeCompare(b.specialty!, "fr"));
  return [
    { id: "media", title: "Médias généralistes", specialized: false, list: media.filter((s) => !s.specialty && !s.investigative && !s.video && !s.factcheck) },
    { id: "investigative", title: "Presse d'investigation", specialized: false, list: media.filter((s) => s.investigative) },
    { id: "factcheck", title: "Fact-checking", specialized: false, list: media.filter((s) => s.factcheck) },
    { id: "video", title: "Chaînes vidéo (YouTube)", specialized: false, list: media.filter((s) => s.video) },
    { id: "specialized", title: "Presse spécialisée", specialized: true, list: specialized },
    ...KINDS.filter((k) => k !== "media").map((k) => ({
      id: k,
      title: KIND_LABEL[k].many.charAt(0).toUpperCase() + KIND_LABEL[k].many.slice(1),
      specialized: false,
      list: sources.filter((s) => s.type === k),
    })),
  ].filter((g) => g.list.length > 0);
}
