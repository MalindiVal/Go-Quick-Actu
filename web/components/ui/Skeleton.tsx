export function Skeleton({ h, w = "100%" }: { h: number; w?: string | number }) {
  return <div className="skeleton" style={{ height: h, width: w }} />;
}