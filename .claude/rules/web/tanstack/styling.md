---
paths:
  - "**/tailwind.config.*"
  - "**/postcss.config.*"
  - "**/src/styles/globals.css"
  - "**/src/components/ui/**/*.tsx"
---

# Styling — Tailwind + shadcn + Nocturne (pigskin local)

> **Supersedes `dot-claude/rules/web/*` for the pigskin `web/app/` workspace.**
> Graduation criteria: `.claude/rules/web/tanstack/graduation.md`.

Rules for Tailwind CSS + shadcn/ui primitives inside `pigskin/web/app/`.
Design source of truth: `pigskin/web/mock/nocturne.css` — the mock's
Nocturne token file. Every color/space/radius/shadow value in the
Tailwind theme MUST trace back to a `var(--*)` in the mock; the mock
stays the source of truth for the palette derivation.

## Tailwind v3, not v4

v4 shipped in early 2025 but shadcn's canonical primitive source is
still written against v3 conventions (`@apply`, arbitrary value
classes, `hsl(var(--…))`). Copy-paste fidelity is the whole point of
shadcn — don't fight it by upgrading to v4 today. Revisit when shadcn
ships v4-native primitives.

`web/app/package.json` pins `tailwindcss: ^3.4.17`.

## shadcn/ui — copy-paste, not dependency

shadcn is a pattern library, not a package. Primitives live inside
the workspace under `web/app/src/components/ui/{primitive}.tsx` and
are owned by the workspace. Consequences:

- The CLI (`npx shadcn-ui add …`) is convenience only; hand-copying
  from `ui.shadcn.com` is equivalent
- Each primitive is modified to match Nocturne tokens BEFORE it's
  committed — never leave the default zinc/neutral palette in place
- Version bumps are opt-in per primitive, not global

Phase 0 baseline: `button`, `table`, `card`, `sheet`, `skeleton`,
`badge` — all in `web/app/src/components/ui/`.

## Design tokens — two-tier

Design system tokens (Nocturne) MUST feed the Tailwind theme, not be
applied ad-hoc. Two-tier approach:

**Static tokens → `web/app/tailwind.config.ts`:**

```ts
theme: {
  extend: {
    colors: {
      bg: "#161826",
      accent: { DEFAULT: "#9184d9", 100: "…", …, 900: "…" },
    },
    spacing: { n1: "2.8px", n2: "5.6px", … },  // Nocturne baseline
    borderRadius: { sm: "4px", md: "8px", lg: "14px" },
    boxShadow: { sm: "…", md: "…", lg: "…" },
    fontSize: { h1: ["42px", { … }], h6: ["13px", { letterSpacing: "0.08em" }] },
  },
}
```

**Runtime-mixed tokens → CSS custom properties in `globals.css`:**

```css
:root {
  --divider: color-mix(in srgb, #e9e9ed 16%, transparent);
  --row-rule: color-mix(in srgb, #e9e9ed 8%, transparent);
  --row-hover: color-mix(in srgb, #e9e9ed 4%, transparent);
}
```

Anything that needs `color-mix()` at runtime stays in CSS. Tailwind's
arbitrary-value syntax works for these, but
`border-[color:var(--divider)]` reads clearer than nested
`color-mix()` calls in class strings.

## Nocturne discipline (opinionated, non-negotiable)

- Primary buttons are OUTLINED, never filled — accent as line and
  glow, never a flood. See `web/app/src/components/ui/button.tsx`
  `btn-primary` variant.
- Inter at weight 500 for headings; hierarchy is size + space, not
  weight
- Density is dense — Nocturne's spacing scale (2.8px baseline) is
  ~0.7× Tailwind's default. Use `n1..n8` tokens, not `p-1..p-8`
- `:focus-visible` is a 2px accent ring, never the browser default.
  Set once in `@layer base` in `globals.css`
- Elevation on dark = hairline edge + ambient shadow, not blur alone

## The design signature — one bold move, quietly everywhere

Nocturne's identifying move: hairline rules that fade to transparent
at both ends over a 48px ramp. This move MUST:

- Live as a semantic class in `globals.css` (`.hr-fade`, `.row-rule`),
  not as ad-hoc utility soup
- Override any conflicting shadcn primitive default. Example:
  `web/app/src/components/ui/table.tsx` `TableRow` adds the
  `.row-rule` class instead of shadcn's default solid `border-b`
- Appear consistently across the app — using it in some tables and
  not others reads as inconsistency, not restraint

This is the ONE bold move the design is allowed. Everything else
stays quiet. See `web/app/src/styles/globals.css` `@layer components`
for both classes.

## The `cn` helper

One utility, one file, named for what it does:

```ts
// web/app/src/lib/cn.ts
import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]): string {
  return twMerge(clsx(inputs));
}
```

`twMerge` resolves conflicts when a variant class overrides a
default. Every shadcn primitive that ships with
`class-variance-authority` variants needs it.

Named `cn.ts` not `utils.ts` — matches what it does; `utils.ts` is
a junk-drawer name. If a second helper earns its keep, add a second
file.

## `content` glob discipline

`web/app/tailwind.config.ts` `content` MUST include every file that
carries a Tailwind class, and NOTHING that doesn't:

```ts
content: ["./index.html", "./src/**/*.{ts,tsx}"]
```

Casting a wider net (`./**/*`) makes hot-reload slow and produces
false-positive class extraction (e.g., the committed generated proto
TS at `src/gen/` contains string literals that look like Tailwind
classes to the scanner).

## Light theme (deferred, but document the plan)

The mock's IMPLEMENTATION-PLAN.md §7 calls for a light-theme token
remap — ramps inverted, surfaces to white, semantic tones re-derived
darker, same geometry, same accent. Ship the toggle only when
"daytime draft on iPhone in sunlight" becomes a real complaint.
Nocturne's dark-only Phase-0 is intentional; a switcher without a
demonstrated need is decoration.
