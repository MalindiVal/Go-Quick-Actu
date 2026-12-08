// Encadré de la colonne latérale, titré.
export function AsideCard({ id, title, children }: { id: string; title: React.ReactNode; children: React.ReactNode }) {
  return (
    <section aria-labelledby={id} className="card aside-card">
      <h2 id={id}>{title}</h2>
      {children}
    </section>
  );
}
