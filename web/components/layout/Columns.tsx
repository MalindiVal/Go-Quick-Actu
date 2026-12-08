// Mise en page en deux colonnes : contenu principal et colonne latérale,
// l'une sous l'autre quand la largeur manque.
export function Columns({ children, as: Tag = "div", className }: { children: React.ReactNode; as?: "div" | "section"; className?: string }) {
  return <Tag className={"two-col" + (className ? " " + className : "")}>{children}</Tag>;
}

export function MainColumn({ children, gap, className }: { children: React.ReactNode; gap?: number; className?: string }) {
  return (
    <div className={"two-col__main" + (className ? " " + className : "")} style={gap !== undefined ? { gap } : undefined}>
      {children}
    </div>
  );
}

// Colonne latérale : <aside> par défaut, <div> pour une simple colonne de
// métadonnées qui n'est pas un contenu annexe.
export function AsideColumn({ children, as: Tag = "aside", className }: { children: React.ReactNode; as?: "aside" | "div"; className?: string }) {
  return <Tag className={"two-col__aside" + (className ? " " + className : "")}>{children}</Tag>;
}
