import Link from "next/link";

export type ChipLink = { href: string; label: React.ReactNode; current?: boolean; title?: string };

// Liste de liens en puces (chips) ou en onglets (tabs). Le lien courant
// porte aria-current="page". Avec label, c'est une <nav> nommée
// (périodes, chaînes...) ; sans, une simple liste de liens.
export function ChipNav({
  items,
  label,
  variant = "chips",
  small,
  scroll,
}: {
  items: ChipLink[];
  label?: string;
  variant?: "chips" | "tabs";
  small?: boolean;
  scroll?: boolean;
}) {
  const item = variant === "tabs" ? "tab" : "chip" + (small ? " chip--small" : "");
  const links = items.map((i) => (
    <Link key={i.href} href={i.href} className={item} title={i.title} aria-current={i.current ? "page" : undefined}>
      {i.label}
    </Link>
  ));
  const className = variant + (scroll ? " chips--scroll" : "");
  return label ? (
    <nav aria-label={label} className={className}>
      {links}
    </nav>
  ) : (
    <div className={className}>{links}</div>
  );
}
