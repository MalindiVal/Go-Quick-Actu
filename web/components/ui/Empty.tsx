import Link from "next/link";

// État vide ou erreur d'une page, avec une action facultative.
export function Empty({ title, children, action }: { title: string; children?: React.ReactNode; action?: { href: string; label: string } }) {
  return (
    <div className="card empty">
      <h2 className="section-title">{title}</h2>
      {children && <p>{children}</p>}
      {action && (
        <Link href={action.href} className="btn">
          {action.label}
        </Link>
      )}
    </div>
  );
}
