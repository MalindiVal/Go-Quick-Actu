import type { Metadata } from "next";
import { TrendsView } from "@/components/views/TrendsView";

export const metadata: Metadata = { title: "Sujets tendances" };

type Props = { searchParams: Promise<{ heures?: string }> };

export default async function TrendsPage({ searchParams }: Props) {
  const { heures } = await searchParams;
  return <TrendsView heures={heures} />;
}
