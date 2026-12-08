import type { Metadata } from "next";
import { hasKey } from "@/lib/actions";
import { AggregateForm } from "@/components/AggregateForm";

import { Page, PageHeader } from "@/components/layout";

export const metadata: Metadata = { title: "Administration", robots: { index: false, follow: false } };

export default async function AdminPage() {
  return (
    <Page>
      <PageHeader title="Administration" lede="Actions protégées par la clé d'admin de l'API." />
      <AggregateForm remembered={await hasKey()} />
    </Page>
  );
}
