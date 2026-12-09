"use client";

import { browserApi } from "@/lib/api/browser";
import { useApi, type ApiOptions } from "./useApi";

// Dernières vérifications des sources de fact-checking.
export function useFactChecks(hours = 168, limit = 20, options?: ApiOptions) {
  return useApi(() => browserApi.factchecks.latest(hours, limit), [hours, limit], options);
}

// Vérifications sur un sujet. Sans mot-clé, pas d'appel.
export function useFactChecksFor(keyword: string | undefined, limit = 6, options?: ApiOptions) {
  const k = keyword?.trim() ?? "";
  return useApi(() => browserApi.factchecks.byKeyword(k, limit), [k, limit], { ...options, enabled: k !== "" && options?.enabled !== false });
}
