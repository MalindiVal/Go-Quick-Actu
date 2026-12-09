import Link from "next/link";
import { Nav } from "./Nav";
import { SearchForm } from "./SearchForm";

// Bandeau du site : logo, navigation principale et recherche.
export function SiteHeader() {
  return (
    <header className="site-header">
      <div className="site-header__inner">
        <Link href="/" className="logo">
          Quick Actu
        </Link>
        <Nav />
        <SearchForm />
      </div>
    </header>
  );
}
