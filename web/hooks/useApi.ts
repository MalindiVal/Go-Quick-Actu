"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import type { ApiResult } from "@/lib/api/types";

export type ApiState<T> = {
  data?: T;
  error?: string;
  /** 
   * Statut HTTP de la dernière réponse ; 0 si le serveur ne répond pas.
  */
  status?: number;
  loading: boolean;
  /** 
   * Relance l'appel.
  */
  refresh: () => void;
};

export type ApiOptions = {
  enabled?: boolean;
  refreshInterval?: number;
};

type Snapshot<T> = Omit<ApiState<T>, "refresh">;

// Appelle un DAO de browserApi depuis un Client Component. deps liste les
// paramètres de l'appel : il est relancé quand l'un d'eux change.
//
//   const { data, error, loading } = useApi(() => browserApi.videos.latest(hours), [hours]);
export function useApi<T>(fetcher: () => Promise<ApiResult<T>>, deps: readonly unknown[], options: ApiOptions = {}): ApiState<T> {
  const { enabled = true, refreshInterval } = options;
  const key = JSON.stringify(deps);
  const [state, setState] = useState<Snapshot<T>>({ loading: enabled });

  // Le dernier fetcher reçu, sans relancer les effets à chaque rendu.
  const fetcherRef = useRef(fetcher);
  useEffect(() => {
    fetcherRef.current = fetcher;
  });

  // Numéro du dernier appel : une réponse arrivée après un appel plus
  // récent (ou après le démontage) est ignorée.
  const lastCall = useRef(0);

  const load = useCallback(async () => {
    const call = ++lastCall.current;
    setState((s) => ({ ...s, loading: true }));
    const res = await fetcherRef.current();
    if (call !== lastCall.current) return;
    setState((s) =>
      res.ok
        ? { data: res.data, status: res.status, loading: false }
        : // Une erreur pendant un rafraîchissement garde les données affichées.
          { data: s.data, error: res.error, status: res.status, loading: false },
    );
  }, []);

  useEffect(() => {
    if (!enabled) {
      setState({ loading: false });
      return;
    }
    // Nouveaux paramètres : les données des précédents ne valent plus.
    setState({ loading: true });
    void load();
    return () => {
      lastCall.current++;
    };
  }, [key, enabled, load]);

  useEffect(() => {
    if (!enabled || !refreshInterval) return;
    const timer = setInterval(() => {
      if (!document.hidden) void load();
    }, refreshInterval);
    return () => clearInterval(timer);
  }, [key, enabled, refreshInterval, load]);

  const refresh = useCallback(() => {
    if (enabled) void load();
  }, [enabled, load]);

  return { ...state, refresh };
}
