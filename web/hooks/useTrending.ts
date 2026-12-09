"use client";

import { browserApi } from "@/lib/api/browser";
import { useApi, type ApiOptions } from "./useApi";

// Sujets tendances de la presse.
export function useTrending(hours = 24, limit = 15, options?: ApiOptions) {
  return useApi(() => browserApi.trending.press(hours, limit), [hours, limit], options);
}

// Tendances hors presse (Google Trends, Reddit).
export function useSocialTrends(options?: ApiOptions) {
  return useApi(() => browserApi.trending.social(), [], options);
}
