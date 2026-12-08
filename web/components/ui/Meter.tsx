export function Meter({ level }: { level: number }) {
  return (
    <div className="meter" aria-hidden="true">
      {[1, 2, 3, 4, 5].map((i) => (
        <span key={i} className={i <= level ? "on" : undefined} />
      ))}
    </div>
  );
}