import type { Metadata } from "next";
import { Inter, Source_Serif_4 } from "next/font/google";
import Link from "next/link";
import { Nav } from "@/components/Nav";
import "./globals.css";

const serif = Source_Serif_4({ subsets: ["latin"], weight: ["400", "600", "700"], variable: "--font-serif" });
const sans = Inter({ subsets: ["latin"], weight: ["400", "500", "600"], variable: "--font-sans" });

export const metadata: Metadata = {
  title: { default: "Quick Actu", template: "%s · Quick Actu" },
  description: "L'actualité française résumée et comparée d'une source à l'autre.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="fr" className={`${serif.variable} ${sans.variable}`}>
      <body>
        <header className="site-header">
          <div className="site-header__inner">
            <Link href="/" className="logo">
              Quick Actu
            </Link>
            <Nav />
            <form action="/synthese" role="search" className="search">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="#6B665C" strokeWidth="2" aria-hidden="true">
                <circle cx="11" cy="11" r="7" />
                <path d="M20 20l-4-4" />
              </svg>
              <label htmlFor="q" className="sr-only">
                Synthétiser un sujet
              </label>
              <input id="q" name="keyword" type="search" placeholder="Synthétiser un sujet (ex. budget)" required />
            </form>
          </div>
        </header>
        {children}
      </body>
    </html>
  );
}
