// Empile ses enfants verticalement, avec un espacement régulier (px).
export function Stack({
  children,
  gap = 12,
  maxWidth,
  className,
  as: Tag = "div",
}: {
  children: React.ReactNode;
  gap?: number;
  maxWidth?: number;
  className?: string;
  as?: "div" | "section" | "ul";
}) {
  return (
    <Tag className={"stack" + (className ? " " + className : "")} style={{ gap, maxWidth }}>
      {children}
    </Tag>
  );
}
