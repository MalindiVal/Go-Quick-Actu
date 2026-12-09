import { Skeleton } from "@/components/ui";

export function StoriesSkeleton() {
  return (
    <>
      <Skeleton h={96} />
      <Skeleton h={280} />
      <div className="grid-major">
        <Skeleton h={220} />
        <Skeleton h={220} />
      </div>
    </>
  );
}



