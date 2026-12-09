"use client";

import { useState } from "react";
import { PROXY_PATH } from "@/lib/api/browser";

// Logo d'une source, lu sur son site par l'API (GET /sources/logo) et
// servi par le proxy de Next. Décoratif : le nom de la source est toujours
// écrit à côté, donc alt vide. Sans logo (site qui refuse les robots), on
// affiche l'initiale de la source.
export function SourceLogo({ name, size = 20 }: { name: string; size?: number }) {
  const [failed, setFailed] = useState(false);
  if (failed) {
    return (
      <span className="source-logo source-logo--initial" style={{ width: size, height: size, fontSize: Math.round(size * 0.55) }} aria-hidden="true">
        {initial(name)}
      </span>
    );
  }
  return (
    <img
      className="source-logo"
      src={`${PROXY_PATH}/sources/logo?name=${encodeURIComponent(name)}`}
      alt=""
      width={size}
      height={size}
      loading="lazy"
      decoding="async"
      onError={() => setFailed(true)}
    />
  );
}

// Logo suivi du nom de la source.
export function SourceName({ name, size = 16, className }: { name: string; size?: number; className?: string }) {
  return (
    <span className={"source-name" + (className ? " " + className : "")}>
      <SourceLogo name={name} size={size} />
      <span>{name}</span>
    </span>
  );
}

// « Le Monde » → « M », « L'Express » → « E ».
function initial(name: string) {
  const rest = name.replace(/^(les?|la|l['’])\s*/i, "");
  return (rest.match(/[\p{L}\p{N}]/u)?.[0] ?? "?").toUpperCase();
}
