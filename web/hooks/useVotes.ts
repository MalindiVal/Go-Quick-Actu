"use client";

import { browserApi } from "@/lib/api/browser";
import { useApi, type ApiOptions } from "./useApi";

// Lois votées à l'Assemblée nationale et au Sénat, avec le vote de chaque groupe.
// Avec une recherche, seulement les lois dont le titre contient ses mots.
export function useVotes(query = "", limit = 30, options?: ApiOptions) {
  const q = query.trim();
  return useApi(() => browserApi.votes.laws(q, limit), [q, limit], options);
}
