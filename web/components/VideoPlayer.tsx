"use client";

import { useState } from "react";
import { isShort, youtubeId } from "@/lib/video";

// Lecteur YouTube en deux temps : d'abord la miniature et un bouton, et
// le lecteur (youtube-nocookie, sans cookie avant la lecture) seulement
// au clic. La page ne charge donc rien de YouTube tant qu'on ne lance pas
// une vidéo.
export function VideoPlayer({ link, title, image }: { link: string; title: string; image?: string }) {
  const [playing, setPlaying] = useState(false);
  const id = youtubeId(link);
  if (!id) return null;
  const className = "video" + (isShort(link) ? " video--short" : "");

  if (playing) {
    return (
      <div className={className}>
        <iframe
          src={`https://www.youtube-nocookie.com/embed/${id}?autoplay=1&rel=0`}
          title={title}
          allow="autoplay; encrypted-media; picture-in-picture; fullscreen"
          allowFullScreen
          referrerPolicy="strict-origin-when-cross-origin"
        />
      </div>
    );
  }
  return (
    <button type="button" className={className + " video--poster"} onClick={() => setPlaying(true)} aria-label={"Lire la vidéo : " + title}>
      <img src={image || `https://i.ytimg.com/vi/${id}/hqdefault.jpg`} alt="" loading="lazy" decoding="async" referrerPolicy="no-referrer" />
      <span className="video__play" aria-hidden="true" />
    </button>
  );
}
