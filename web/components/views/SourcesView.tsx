"use client";

import Link from "next/link";
import { useSources } from "@/hooks";
import type { Source } from "@/lib/api/types";
import { KINDS, KIND_LABEL, topicHref } from "@/lib/format";
import { ListSkeleton } from "@/components/ui/skeletons/ListSkeleton";
import { Empty, KindTag, SourceName } from "@/components/ui";
import { Page, PageHeader, Section } from "@/components/layout";

export function SourcesView() {
  const { data, error, loading } = useSources();

  return (
    <Page busy={loading && !data}>
      <PageHeader
        title={data ? `Les ${data.sources.length} sources` : "Les sources"}
        lede="Médias généralistes, presse d'investigation, fact-checking, chaînes vidéo, presse spécialisée, institutions, réseaux sociaux et partis politiques. Les titres et partis qui ne publient pas de flux RSS accessible ne peuvent pas être suivis."
        maxWidth={760}
      >
        {data && <div className="note note--sand">{data.note}</div>}
      </PageHeader>

      {data ? (
        groups(data.sources).map((g) => (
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
