// Contenu principal d'une page (<main>). busy : page en chargement.
// flush : sans espacement automatique entre les blocs, pour les pages qui
// règlent elles-mêmes leurs marges.
export function Page({ children, busy, label, flush }: { children: React.ReactNode; busy?: boolean; label?: string; flush?: boolean }) {
  return (
    <main className={flush ? "page page--flush" : "page"} aria-busy={busy || undefined} aria-label={label}>
      {children}
    </main>
  );
}
