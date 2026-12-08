// Grille de cartes : autant de colonnes d'au moins min px que la largeur
// le permet, une seule sur mobile.
export function Grid({ children, min = 260, gap = 20, className }: { children: React.ReactNode; min?: number; gap?: number | string; className?: string }) {
  return (
    <div className={"grid-auto" + (className ? " " + className : "")} style={{ ["--grid-min" as string]: min + "px", gap }}>
      {children}
    </div>
  );
}
