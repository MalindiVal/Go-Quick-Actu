import type { NextRequest } from "next/server";
import { API_URL } from "@/lib/api";

/* Durée de cache (secondes) de chaque route, la même que dans les DAO :
  une page et un hook qui lisent la même URL partagent la réponse.
  */
const ROUTES: Record<string, number> = {
  articles: 60,
  countries: 300,
  digest: 60,
  factchecks: 300,
  sources: 3600,
  synthesis: 900,
  "synthesis/topic": 900,
  "synthesis/country": 900,
  topics: 3600,
  trending: 300,
  "trending/social": 600,
  // Images : pas de cache Next (il garderait aussi les échecs). L'API
  // garde les logos en mémoire et autorise le navigateur à les garder.
  "sources/logo": 0,
  videos: 300,
  votes: 3600,
};

export async function GET(request: NextRequest, { params }: { params: Promise<{ path: string[] }> }) {
  const endpoint = (await params).path.join("/");
  const revalidate = ROUTES[endpoint];
  if (revalidate === undefined) {
    return Response.json({ error: `Route inconnue : /${endpoint}` }, { status: 404 });
  }

  let upstream: Response;
  try {
    upstream = await fetch(`${API_URL}/${endpoint}${request.nextUrl.search}`, {
      headers: { Accept: "application/json" },
      next: { revalidate },
    });
  } catch {
    return Response.json({ error: "L'API ne répond pas." }, { status: 502 });
  }

  return new Response(upstream.body, {
    status: upstream.status,
    headers: {
      "Content-Type": upstream.headers.get("Content-Type") ?? "application/json",
      // Next garde déjà la réponse en cache : le navigateur redemande,
      // sauf si l'API autorise un cache (logos).
      "Cache-Control": upstream.headers.get("Cache-Control") ?? "no-store",
    },
  });
}
