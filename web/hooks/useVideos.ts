"use client";

import { browserApi } from "@/lib/api/browser";
import { useApi, type ApiOptions } from "./useApi";

// Dernières vidéos des chaînes YouTube suivies.
export function useVideos(hours = 48, limit = 24, options?: ApiOptions) {
  return useApi(() => browserApi.videos.latest(hours, limit), [hours, limit], options);
}
