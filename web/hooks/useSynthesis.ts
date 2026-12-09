"use client";

import { browserApi } from "@/lib/api/browser";
import { useApi, type ApiOptions } from "./useApi";

// Synthèse multi-sources d'un mot-clé. Sans mot-clé, pas d'appel. Une
// synthèse coûte un appel au modèle local : à ne pas relancer en boucle.
export function useSynthesis(keyword: string | undefined, options?: ApiOptions) {
  const k = keyword?.trim() ?? "";
  return useApi(() => browserApi.syntheses.byKeyword(k), [k], { ...options, enabled: k !== "" && options?.enabled !== false });
}

// Principaux événements d'un type d'actualité sur les dernières heures.
export function useTopicSynthesis(topic: string, hours: number, options?: ApiOptions) {
  return useApi(() => browserApi.syntheses.byTopic(topic, hours), [topic, hours], options);
}

// Principaux événements concernant un pays (code ISO) sur les dernières heures.
export function useCountrySynthesis(country: string, hours: number, options?: ApiOptions) {
  return useApi(() => browserApi.syntheses.byCountry(country, hours), [country, hours], options);
}
