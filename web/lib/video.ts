// Vidéos YouTube : reconnues à leur lien (watch, shorts, live, youtu.be).

const YOUTUBE = /^https?:\/\/(?:www\.|m\.)?(?:youtube\.com\/(?:watch\?(?:[^#]*&)?v=|shorts\/|live\/|embed\/)|youtu\.be\/)([\w-]{11})/;

export function youtubeId(link: string): string | null {
  return YOUTUBE.exec(link)?.[1] ?? null;
}

// Les Shorts sont verticaux.
export function isShort(link: string): boolean {
  return /youtube\.com\/shorts\//.test(link);
}

export function isVideo(link: string): boolean {
  return youtubeId(link) !== null;
}
