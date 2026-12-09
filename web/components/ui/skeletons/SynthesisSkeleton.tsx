import { Skeleton } from "@/components/ui";
import { AsideColumn, Columns, Grid, MainColumn } from "@/components/layout";


export function SynthesisSkeleton() {
  return (
    <>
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
    </>
  );
}