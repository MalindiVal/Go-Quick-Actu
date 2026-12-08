"use client";

import { useState } from "react";

// Image d'un article, chargée directement depuis le site du média.
// Décorative (le titre est juste à côté), donc alt vide. Si le média
// refuse l'image ou qu'elle a disparu, le cadre disparaît au lieu
// d'afficher une icône cassée.
export function ArticleImage({ src, className, credit }: { src?: string; className?: string; credit?: string }) {
  const [failed, setFailed] = useState(false);
  if (!src || failed) return null;
  return (
    <figure className={"article-img " + (className ?? "")}>
      {/* Images de domaines variés et inconnus : pas de next/image. */}
      <img src={src} alt="" loading="lazy" decoding="async" referrerPolicy="no-referrer" onError={() => setFailed(true)} />
      {credit && <figcaption>Image : {credit}</figcaption>}
    </figure>
  );
}
