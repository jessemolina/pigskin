import * as React from "react";
import { cn } from "~/lib/cn";

const Card = React.forwardRef<
  HTMLDivElement,
  React.HTMLAttributes<HTMLDivElement>
>(({ className, ...props }, ref) => (
  <div
    ref={ref}
    className={cn(
      "flex flex-col gap-n2 rounded-md bg-surface p-n3",
      className,
    )}
    {...props}
  />
));
Card.displayName = "Card";

const CardKicker = React.forwardRef<
  HTMLSpanElement,
  React.HTMLAttributes<HTMLSpanElement>
>(({ className, ...props }, ref) => (
  <span
    ref={ref}
    className={cn(
      "text-[10px] uppercase tracking-[0.1em] text-accent",
      className,
    )}
    {...props}
  />
));
CardKicker.displayName = "CardKicker";

const CardTitle = React.forwardRef<
  HTMLHeadingElement,
  React.HTMLAttributes<HTMLHeadingElement>
>(({ className, ...props }, ref) => (
  <h3
    ref={ref}
    className={cn("text-[17px] font-medium leading-tight", className)}
    {...props}
  />
));
CardTitle.displayName = "CardTitle";

const CardBody = React.forwardRef<
  HTMLParagraphElement,
  React.HTMLAttributes<HTMLParagraphElement>
>(({ className, ...props }, ref) => (
  <p
    ref={ref}
    className={cn("m-0 flex-1 text-[13px] opacity-80", className)}
    {...props}
  />
));
CardBody.displayName = "CardBody";

const CardMeta = React.forwardRef<
  HTMLDivElement,
  React.HTMLAttributes<HTMLDivElement>
>(({ className, ...props }, ref) => (
  <div
    ref={ref}
    className={cn(
      "flex items-center gap-1.5 text-[11px] text-text/50",
      className,
    )}
    {...props}
  />
));
CardMeta.displayName = "CardMeta";

export { Card, CardKicker, CardTitle, CardBody, CardMeta };
