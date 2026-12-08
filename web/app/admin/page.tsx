import type { Metadata } from "next";
import { hasKey } from "./actions";
import { AggregateForm } from "./AggregateForm";

export const metadata: Metadata = { title: "Administration", robots: { index: false, follow: false } };

export default async function AdminPage() {
  return (
    <main className="page">
      <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
        <h1 className="title-xl">Administration</h1>
        <p className="muted">Actions protégées par la clé d&apos;admin de l&apos;API.</p>
      </div>
      <AggregateForm remembered={await hasKey()} />
    </main>
  );
}
