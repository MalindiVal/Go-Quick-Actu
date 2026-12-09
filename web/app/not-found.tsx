import { Empty } from "@/components/ui";
import { Page } from "@/components/layout";

export default function NotFound() {
  return (
    <Page>
      <Empty title="Page introuvable" action={{ href: "/", label: "Retour aux éditions" }} />
    </Page>
  );
}
