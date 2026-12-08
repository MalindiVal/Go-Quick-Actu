"use client";

import { useActionState } from "react";
import { aggregate, forgetKey, type AggregateState } from "@/lib/actions";
import { formatTime } from "@/lib/format";

const INITIAL: AggregateState = { status: "idle", message: "" };

export function AggregateForm({ remembered }: { remembered: boolean }) {
  const [state, action, pending] = useActionState(aggregate, INITIAL);
  // Le cookie posé par l'action rafraîchit la page : remembered suffit.
  const keyKnown = remembered;

  return (
    <section aria-labelledby="maj" className="card" style={{ padding: 28, display: "flex", flexDirection: "column", gap: 16, maxWidth: 640 }}>
      <h2 id="maj" className="section-title">
        Mettre à jour les articles
      </h2>
      <p className="muted" style={{ lineHeight: 1.5 }}>
        Relit tous les flux RSS et fait analyser les nouveaux contenus par l&apos;IA. Les articles déjà analysés ne sont pas renvoyés au
        modèle. L&apos;opération tourne en arrière-plan et peut prendre plusieurs minutes.
      </p>
      <form action={action} style={{ display: "flex", flexWrap: "wrap", gap: 12, alignItems: "flex-end" }}>
        {!keyKnown && (
          <label style={{ display: "flex", flexDirection: "column", gap: 6, flex: "1 1 260px", fontSize: 13, fontWeight: 500 }}>
            Clé d&apos;admin (ADMIN_API_KEY)
            <input
              name="key"
              type="password"
              autoComplete="current-password"
              required
              style={{ height: 44, border: "1px solid var(--line-strong)", borderRadius: 8, padding: "0 12px", font: "inherit" }}
            />
          </label>
        )}
        <button type="submit" className="btn" disabled={pending} aria-busy={pending}>
          {pending ? "Lancement…" : "Mettre à jour les articles"}
        </button>
      </form>

      <div role="status" aria-live="polite">
        {state.status !== "idle" && (
          <div className={"note " + (state.status === "error" ? "note--warn" : "note--sand")}>
            {state.message}
            {state.at && <span className="subtle"> ({formatTime(state.at)})</span>}
          </div>
        )}
      </div>

      {keyKnown && (
        <form action={forgetKey}>
          <button type="submit" className="link-arrow" style={{ background: "none", border: 0, padding: 0, color: "var(--link)" }}>
            Oublier la clé sur ce navigateur
          </button>
        </form>
      )}
    </section>
  );
}
