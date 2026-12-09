import type { Metadata } from "next";
import { synthesisHref } from "@/lib/format";
import { SynthesisView } from "@/components/views/SynthesisView";
import { ChipNav } from "@/components/ui";
import { Page, PageHeader } from "@/components/layout";

type Props = { searchParams: Promise<{ keyword?: string }> };

export async function generateMetadata({ searchParams }: Props): Promise<Metadata> {
  const { keyword } = await searchParams;
  return { title: keyword ? `Synthèse : ${keyword}` : "Synthèses" };
}

const SUGGESTIONS = ["budget", "climat", "grève", "élections", "inflation", "santé"];

export default async function SynthesePage({ searchParams }: Props) {
  const keyword = (await searchParams).keyword?.trim();
  if (keyword) return <SynthesisView keyword={keyword} />;

  return (
    <Page>
      <PageHeader
        kicker={<strong>Synthèse multi-sources</strong>}
        title="Un sujet, toutes les sources"
        lede="Tape un mot-clé dans la recherche : l'IA rassemble les faits que toutes les sources rapportent, puis montre comment chacune les présente."
        maxWidth={720}
      />
      <ChipNav items={SUGGESTIONS.map((s) => ({ href: synthesisHref(s), label: s }))} />
    </Page>
  );
}
