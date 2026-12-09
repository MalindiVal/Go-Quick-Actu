"use client";

import { useRouter } from "next/navigation";
import { useTransition } from "react";
import { useDigest } from "@/hooks";
import { formatTime } from "@/lib/format";

export function LiveUpdates({ generatedAt }: { generatedAt: string }) {
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const { data } = useDigest("direct", undefined, { refreshInterval: 60_000 });

  const newer = data && Date.parse(data.generated_at) > Date.parse(generatedAt) ? data : undefined;

  return (
    <div role="status" aria-live="polite">
      {newer && (
        <div className="note note--sand" style={{ display: "flex", flexWrap: "wrap", alignItems: "center", gap: "6px 16px" }}>
          <span>
            <span className="live-dot" aria-hidden="true" /> Le direct a été mis à jour à {formatTime(newer.generated_at)}.
          </span>
          <button
            type="button"
            className="link-arrow"
            style={{ background: "none", border: 0, padding: 0, color: "var(--link)", font: "inherit" }}
            disabled={pending}
            onClick={() => startTransition(() => router.refresh())}
          >
            {pending ? "Chargement…" : "Afficher →"}
          </button>
        </div>
      )}
    </div>
  );
}
