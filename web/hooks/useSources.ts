"use client";

import { browserApi } from "@/lib/api/browser";
import { useApi, type ApiOptions } from "./useApi";

// Sources agrégées.
export function useSources(options?: ApiOptions) {
  return useApi(() => browserApi.sources.getAll(), [], options);
}

// Types d'actualité.
export function useTopics(options?: ApiOptions) {
  return useApi(() => browserApi.sources.getTopics(), [], options);
}
