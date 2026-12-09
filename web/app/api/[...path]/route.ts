import type { NextRequest } from "next/server";
import { API_URL } from "@/lib/api";

/* Durée de cache (secondes) de chaque route, la même que dans les DAO :
  une page et un hook qui lisent la même URL partagent la réponse.
  */
const ROUTES: Record<string, number> = {
  articles: 60,
  digest: 60,
  factchecks: 300,
  sources: 3600,
  synthesis: 900,
  "synthesis/topic": 900,
  topics: 3600,
  trending: 300,
  "trending/social": 600,
  videos: 300,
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
      "Cache-Control": "no-store",
    },
  });
}
