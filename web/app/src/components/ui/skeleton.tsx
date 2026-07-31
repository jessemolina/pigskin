import { cn } from "@/lib/cn";

// Skeleton — restrained pulse over the surface color. Nocturne
// discipline: no bright accent shimmer; the loading state is a quiet
// hairline, not a light show.
function Skeleton({
  className,
  ...props
}: React.HTMLAttributes<HTMLDivElement>) {
  return (
    <div
      className={cn(
        "animate-pulse rounded-sm bg-white/[0.06]",
        className,
      )}
      {...props}
    />
  );
}

export { Skeleton };
