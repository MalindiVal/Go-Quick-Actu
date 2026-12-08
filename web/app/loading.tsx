import { Skeleton } from "@/components/ui";
import { Page } from "@/components/layout";

// Affiché pendant que l'API génère ou renvoie l'édition (une édition pas
// encore en base est générée par le modèle à la première demande).
export default function Loading() {
  return (
    <Page busy label="Chargement">
      <Skeleton h={56} w="60%" />
      <Skeleton h={96} />
      <Skeleton h={280} />
      <div className="grid-major">
        <Skeleton h={220} />
        <Skeleton h={220} />
      </div>
    </Page>
  );
}
