import type { Metadata } from "next";
import { CountriesView } from "@/components/views/CountriesView";

export const metadata: Metadata = { title: "Pays" };

export default function CountriesPage() {
  return <CountriesView />;
}
