import { Skeleton } from "@/components/ui";

// Une synthèse demande un appel au modèle : cela peut prendre du temps.
export default function Loading() {
  return (
    <main className="page" aria-busy="true">
      <p className="subtle">L&apos;IA compare les sources… cela peut prendre une minute.</p>
      <Skeleton h={56} w="50%" />
      <div className="two-col">
        <div className="two-col__main">
          <Skeleton h={240} />
          <div className="perspectives">
            <Skeleton h={220} />
            <Skeleton h={220} />
            <Skeleton h={220} />
            <Skeleton h={220} />
          </div>
        </div>
        <div className="two-col__aside">
          <Skeleton h={200} />
          <Skeleton h={180} />
        </div>
      </div>
    </main>
  );
}
