import type { Metadata } from "next";
import { CountryView } from "@/components/views/CountryView";

type Props = { params: Promise<{ code: string }>; searchParams: Promise<{ hours?: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  return { title: decodeURIComponent((await params).code).toUpperCase() };
}

export default async function CountryPage({ params, searchParams }: Props) {
  const code = decodeURIComponent((await params).code);
  const { hours } = await searchParams;
  return <CountryView code={code} hours={hours} />;
}
