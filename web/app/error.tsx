"use client";

import { Page } from "@/components/layout";

export default function Error({ reset }: { error: Error; reset: () => void }) {
  return (
    <Page>
      <div className="card empty">
        <h2 className="section-title">Une erreur est survenue</h2>
        <p>La page n&apos;a pas pu s&apos;afficher.</p>
        <button type="button" className="btn" onClick={reset}>
          Réessayer
        </button>
      </div>
    </Page>
  );
}
