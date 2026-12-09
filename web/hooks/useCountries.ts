"use client";

import { browserApi } from "@/lib/api/browser";
import { useApi, type ApiOptions } from "./useApi";

// Pays dont parlent les contenus des dernières heures, avec leur nombre de contenus.
export function useCountries(hours = 168, options?: ApiOptions) {
  return useApi(() => browserApi.countries.covered(hours), [hours], options);
}
