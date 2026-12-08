import { Empty } from "@/components/ui";

export default function NotFound() {
  return (
    <main className="page">
      <Empty title="Page introuvable" action={{ href: "/", label: "Retour aux éditions" }} />
    </main>
  );
}
