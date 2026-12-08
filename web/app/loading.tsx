import { Skeleton } from "@/components/ui";

// Affiché pendant que l'API génère ou renvoie l'édition (une édition pas
// encore en base est générée par le modèle à la première demande).
export default function Loading() {
  return (
    <main className="page" aria-busy="true" aria-label="Chargement">
      <Skeleton h={56} w="60%" />
      <Skeleton h={96} />
      <Skeleton h={280} />
      <div className="grid-major">
        <Skeleton h={220} />
        <Skeleton h={220} />
      </div>
    </main>
  );
}
