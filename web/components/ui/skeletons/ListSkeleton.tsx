import { Skeleton } from "@/components/ui";

export function ListSkeleton({ rows = 6, h = 64 }: { rows?: number; h?: number }) {
  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
      {Array.from({ length: rows }, (_, i) => (
        <Skeleton key={i} h={h} />
      ))}
    </div>
  );
}