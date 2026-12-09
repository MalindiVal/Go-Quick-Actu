import type { Metadata } from "next";
import { VideosView } from "@/components/views/VideosView";

export const metadata: Metadata = { title: "Vidéos" };

type Props = { searchParams: Promise<{ heures?: string; chaine?: string }> };

export default async function VideosPage({ searchParams }: Props) {
  const { heures, chaine } = await searchParams;
  return <VideosView heures={heures} chaine={chaine} />;
}
