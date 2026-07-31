import * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "~/lib/cn";

// Badge — Nocturne .tag shape: 11px, tracked, small radius, dark
// tinted ground with light text at the ramp's step-100.
const badgeVariants = cva(
  "inline-flex items-center rounded px-2.5 py-[3px] text-[11px] tracking-[0.02em] font-medium",
  {
    variants: {
      variant: {
        accent: "bg-accent-800 text-accent-100",
        accent2: "bg-accent-2-800 text-accent-2-100",
        neutral: "bg-neutral-800 text-neutral-100",
        outline: "border border-accent text-accent",
      },
    },
    defaultVariants: {
      variant: "neutral",
    },
  },
);

export interface BadgeProps
  extends React.HTMLAttributes<HTMLSpanElement>,
    VariantProps<typeof badgeVariants> {}

function Badge({ className, variant, ...props }: BadgeProps) {
  return (
    <span
      className={cn(badgeVariants({ variant }), className)}
      {...props}
    />
  );
}

export { Badge, badgeVariants };
