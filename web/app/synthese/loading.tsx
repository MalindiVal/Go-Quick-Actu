import { Skeleton } from "@/components/ui";
import { AsideColumn, Columns, MainColumn, Page } from "@/components/layout";

// Une synthèse demande un appel au modèle : cela peut prendre du temps.
export default function Loading() {
  return (
    <Page busy>
      <p className="subtle">L&apos;IA compare les sources… cela peut prendre une minute.</p>
      <Skeleton h={56} w="50%" />
      <Columns>
        <MainColumn>
          <Skeleton h={240} />
          <div className="perspectives">
            <Skeleton h={220} />
            <Skeleton h={220} />
            <Skeleton h={220} />
            <Skeleton h={220} />
          </div>
        </MainColumn>
        <AsideColumn as="div">
          <Skeleton h={200} />
          <Skeleton h={180} />
        </AsideColumn>
      </Columns>
    </Page>
  );
}
