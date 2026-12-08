import path from "node:path";
import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // Image Docker légère : .next/standalone contient le serveur et ses dépendances.
  output: "standalone",
  // Racine du projet : sans ça, Next prend un package-lock.json d'un dossier parent.
  turbopack: { root: path.resolve(__dirname) },
  outputFileTracingRoot: path.resolve(__dirname),
};

export default nextConfig;
