// En-tête de page : surtitre, titre, chapô, puis contenu libre (une note).
// aside (filtres, périodes) se place à droite, et l'en-tête est alors
// séparé du contenu par un filet.
export function PageHeader({
  title,
  kicker,
  lede,
  aside,
  children,
  maxWidth,
}: {
  title: React.ReactNode;
  kicker?: React.ReactNode;
  lede?: React.ReactNode;
  aside?: React.ReactNode;
  children?: React.ReactNode;
  maxWidth?: number;
}) {
  const text = (
    <div className="page-header__text" style={{ maxWidth }}>
      {kicker && <div className="kicker">{kicker}</div>}
      <h1 className="title-xl">{title}</h1>
      {lede && <p className="lede muted">{lede}</p>}
      {children}
    </div>
  );
  if (!aside) return <header className="page-header">{text}</header>;
  return (
    <header className="page-header page-header--aside divider">
      {text}
      {aside}
    </header>
  );
}
