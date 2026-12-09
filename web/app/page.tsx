import { currentEdition, isEdition, type EditionId } from "@/lib/editions";
import { HomeView } from "@/components/views/HomeView";

type Props = { searchParams: Promise<{ edition?: string; date?: string }> };

const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;

// L'édition par défaut dépend de l'heure du serveur : elle est choisie ici,
// pas dans le navigateur. Les données sont chargées par HomeView.
export default async function Home({ searchParams }: Props) {
  const sp = await searchParams;
  const edition: EditionId = isEdition(sp.edition) ? sp.edition : currentEdition();
  const date = sp.date && DATE_RE.test(sp.date) ? sp.date : undefined;
  return <HomeView edition={edition} date={date} />;
}
