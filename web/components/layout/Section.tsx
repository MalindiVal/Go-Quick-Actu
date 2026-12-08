import Link from "next/link";

type TitleVariant = "eyebrow" | "section" | "large";

const TITLE_CLASS: Record<TitleVariant, string> = {
  eyebrow: "eyebrow section__eyebrow",
  section: "section-title",
  large: "title-l",
};

// Section titrée d'une page. Le titre nomme la section (aria-labelledby).
// action : lien « voir tout » aligné à droite du titre. divided : filet
// au-dessus, pour séparer un grand bloc du précédent.
export function Section({
  id,
  title,
  titleVariant = "section",
  lede,
  action,
  divided,
  gap = 12,
  headerMaxWidth,
  className,
  children,
}: {
  id: string;
  title: React.ReactNode;
  titleVariant?: TitleVariant;
  lede?: React.ReactNode;
  action?: { href: string; label: string };
  divided?: boolean;
  gap?: number;
  headerMaxWidth?: number;
  className?: string;
  children: React.ReactNode;
}) {
  const heading = (
    <h2 id={id} className={TITLE_CLASS[titleVariant]}>
      {title}
    </h2>
  );
  return (
    <section aria-labelledby={id} className={"section" + (divided ? " section--divided" : "") + (className ? " " + className : "")} style={{ gap }}>
      {(lede || action) ? (
        <div className="section__head" style={{ maxWidth: headerMaxWidth }}>
          <div className="section__heading">
            {heading}
            {action && (
              <Link href={action.href} className="subtle">
                {action.label}
              </Link>
            )}
          </div>
          {lede && <p className="muted">{lede}</p>}
        </div>
      ) : (
        heading
      )}
      {children}
    </section>
  );
}
