"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

const LINKS = [
  { href: "/", label: "Éditions", match: (p: string) => p === "/" },
  { href: "/tendances", label: "Tendances", match: (p: string) => p.startsWith("/tendances") },
  { href: "/videos", label: "Vidéos", match: (p: string) => p.startsWith("/videos") },
  { href: "/verifications", label: "Vérifications", match: (p: string) => p.startsWith("/verifications") },
  { href: "/synthese", label: "Synthèses", match: (p: string) => p.startsWith("/synthese") },
  { href: "/types", label: "Types", match: (p: string) => p.startsWith("/types") },
  { href: "/pays", label: "Pays", match: (p: string) => p.startsWith("/pays") },
  { href: "/votes", label: "Votes", match: (p: string) => p.startsWith("/votes") },
  { href: "/sources", label: "Sources", match: (p: string) => p.startsWith("/sources") },
];

export function Nav() {
  const pathname = usePathname();
  return (
    <nav aria-label="Navigation principale" className="nav">
      {LINKS.map((l) => (
        <Link key={l.href} href={l.href} aria-current={l.match(pathname) ? "page" : undefined}>
          {l.label}
        </Link>
      ))}
    </nav>
  );
}
