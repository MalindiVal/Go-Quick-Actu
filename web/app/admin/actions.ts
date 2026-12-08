"use server";

import { cookies } from "next/headers";
import { API_URL } from "@/lib/api";

// La clé d'admin est saisie dans le formulaire puis gardée dans un cookie
// httpOnly : le JavaScript du navigateur ne peut pas la lire, et seul ce
// serveur la transmet à l'API (en-tête X-API-Key).
const COOKIE = "qa_admin_key";

export type AggregateState = {
  status: "idle" | "started" | "running" | "error";
  message: string;
  at?: string;
};

export async function aggregate(_prev: AggregateState, form: FormData): Promise<AggregateState> {
  const jar = await cookies();
  const typed = String(form.get("key") ?? "").trim();
  const key = typed || jar.get(COOKIE)?.value;
  if (!key) return { status: "error", message: "Saisis la clé d'admin (ADMIN_API_KEY)." };

  let res: Response;
  try {
    res = await fetch(API_URL + "/aggregate", { method: "POST", headers: { "X-API-Key": key }, cache: "no-store" });
  } catch {
    return { status: "error", message: "L'API ne répond pas (" + API_URL + ")." };
  }
  const body = await res.json().catch(() => ({}));
  const at = new Date().toISOString();

  if (res.status === 401 || res.status === 503) {
    jar.delete(COOKIE);
    return { status: "error", message: body.error ?? "Clé refusée.", at };
  }

  // La clé est valide : on la garde 8 heures pour ne pas la ressaisir.
  jar.set(COOKIE, key, {
    httpOnly: true,
    sameSite: "strict",
    secure: process.env.NODE_ENV === "production",
    path: "/admin",
    maxAge: 8 * 3600,
  });

  if (res.status === 202)
    return { status: "started", message: "Agrégation lancée. Les nouveaux articles arrivent au fil de l'analyse par l'IA.", at };
  if (res.status === 409) return { status: "running", message: "Une agrégation est déjà en cours.", at };
  return { status: "error", message: body.error ?? "Erreur " + res.status, at };
}

export async function forgetKey() {
  (await cookies()).delete({ name: COOKIE, path: "/admin" });
}

export async function hasKey() {
  return Boolean((await cookies()).get(COOKIE)?.value);
}
