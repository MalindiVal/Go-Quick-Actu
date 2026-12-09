import type { Metadata } from "next";
import { VotesView } from "@/components/views/VotesView";

export const metadata: Metadata = { title: "Votes au Parlement" };

type Props = { searchParams: Promise<{ q?: string }> };

export default async function VotesPage({ searchParams }: Props) {
  const q = (await searchParams).q?.trim() ?? "";
  return <VotesView key={q} query={q} />;
}
