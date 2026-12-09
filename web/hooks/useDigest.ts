"use client";

import { browserApi } from "@/lib/api/browser";
import { useApi, type ApiOptions } from "./useApi";

// Une édition du résumé (matin, midi, soir ou direct), à une date
// (AAAA-MM-JJ) ou du jour.
export function useDigest(edition: string, date?: string, options?: ApiOptions) {
  return useApi(() => browserApi.digests.get(edition, date), [edition, date], options);
}
