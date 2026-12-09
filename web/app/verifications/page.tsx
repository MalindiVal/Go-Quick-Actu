import type { Metadata } from "next";
import { FactChecksView } from "@/components/views/FactChecksView";

export const metadata: Metadata = { title: "Vérifications des faits" };

type Props = { searchParams: Promise<{ heures?: string }> };

export default async function FactChecksPage({ searchParams }: Props) {
  const { heures } = await searchParams;
  return <FactChecksView heures={heures} />;
}
