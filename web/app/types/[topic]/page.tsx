import type { Metadata } from "next";
import { TopicView } from "@/components/views/TopicView";

type Props = { params: Promise<{ topic: string }>; searchParams: Promise<{ hours?: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  return { title: decodeURIComponent((await params).topic) };
}

export default async function TopicPage({ params, searchParams }: Props) {
  const topic = decodeURIComponent((await params).topic);
  const { hours } = await searchParams;
  return <TopicView topic={topic} hours={hours} />;
}
