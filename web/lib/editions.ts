export const EDITIONS = [
  { id: "8h", label: "8 h", sub: "Matin", title: "Édition de 8 h" },
  { id: "12h", label: "12 h", sub: "Midi", title: "Édition de midi" },
  { id: "20h", label: "20 h", sub: "Soir", title: "Édition de 20 h" },
  { id: "direct", label: "Direct", sub: "3 h", title: "En direct" },
] as const;

export type EditionId = (typeof EDITIONS)[number]["id"];

export function isEdition(v: unknown): v is EditionId {
  return EDITIONS.some((e) => e.id === v);
}

// Dernière édition parue à l'heure de Paris ; avant 8 h, le direct.
export function currentEdition(now = new Date()): EditionId {
  const hour = Number(
    new Intl.DateTimeFormat("fr-FR", { timeZone: "Europe/Paris", hour: "numeric", hour12: false }).format(now),
  );
  if (hour >= 20) return "20h";
  if (hour >= 12) return "12h";
  if (hour >= 8) return "8h";
  return "direct";
}

export function editionTitle(id: EditionId) {
  return EDITIONS.find((e) => e.id === id)!.title;
}
