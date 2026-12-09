import type { Metadata } from "next";
import { TypesView } from "@/components/views/TypesView";

export const metadata: Metadata = { title: "Types d'actualité" };

export default function TypesPage() {
  return <TypesView />;
}
