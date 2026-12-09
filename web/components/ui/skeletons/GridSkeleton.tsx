import { Skeleton } from "@/components/ui";
import { Grid } from "@/components/layout";

export function GridSkeleton({ cards = 6, h = 240, min = 300 }: { cards?: number; h?: number; min?: number }) {
  return (
    <Grid min={min}>
      {Array.from({ length: cards }, (_, i) => (
        <Skeleton key={i} h={h} />
      ))}
    </Grid>
  );
}