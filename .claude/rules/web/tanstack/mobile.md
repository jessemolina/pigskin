---
paths:
  - "**/index.html"
  - "**/src/routes/__root.tsx"
  - "**/src/styles/globals.css"
---

# Mobile — iOS Safari checklist (pigskin local)

> **Supersedes `dot-claude/rules/web/*` for the pigskin `web/app/` workspace.**
> Graduation criteria: `.claude/rules/web/tanstack/graduation.md`.

Rules for any pigskin route reachable from iPhone Safari. Draft-day
usage is over Tailscale on cellular — Safari-specific quirks are
the difference between "usable" and "unusable at the draft table."

The seven items below are **all non-negotiable**. Each one, if
omitted, produces a visible bug that a desktop Chrome test will never
catch.

## 1. Viewport meta

`web/app/index.html` head MUST declare:

```html
<meta name="viewport"
  content="width=device-width, initial-scale=1, viewport-fit=cover" />
```

`viewport-fit=cover` is the switch that turns on `env(safe-area-inset-*)`.
Without it, safe-area padding is a no-op and content clips behind the
Dynamic Island / home indicator.

## 2. `100dvh`, never `100vh`

`web/app/src/styles/globals.css`:

```css
body { min-height: 100dvh; }
#root { min-height: 100dvh; }
```

`100vh` on iOS Safari is the viewport with the toolbar HIDDEN. When
the toolbar collapses on scroll, `vh`-sized elements overflow by
~50px and push sticky bottom nav off-screen. `dvh` shrinks with the
toolbar.

## 3. Safe-area insets on header + bottom nav

Anything at the top or bottom edge MUST pad with the appropriate inset.
See `web/app/src/routes/__root.tsx` header + main:

```tsx
<header style={{ paddingTop: "max(env(safe-area-inset-top), 11.2px)" }}>
<main style={{ paddingBottom: "env(safe-area-inset-bottom)" }}>
```

`max()` guarantees a minimum padding on devices without a notch.
Sheets and modals that anchor to an edge follow the same rule (see
`web/app/src/components/ui/sheet.tsx` bottom variant).

## 4. Text inputs at 16px minimum

`web/app/src/styles/globals.css` `@layer base`:

```css
input, textarea, select { font-size: 16px; }
```

Below 16px, iOS zooms on focus and **does not zoom back**. The user
is stuck at magnified UI for the rest of the session. Enforce at the
base layer, not per-component — any missed control is a permanent
zoom trap.

## 5. Kill the tap-highlight flash

`web/app/src/styles/globals.css`:

```css
body { -webkit-tap-highlight-color: transparent; }
```

`tap-highlight-color` is the grey/blue overlay iOS paints on every
tap. It reads as low quality on dark themes especially. Kill at the
body root.

`touch-action: manipulation` on interactive elements opts out of
double-tap-to-zoom detection, which historically added 300ms latency.
Modern iOS defaults are better but the property is free insurance —
add it to high-frequency tap targets (Draft button, filter chips).

## 6. Text-size-adjust discipline

`web/app/src/styles/globals.css` `@layer base`:

```css
html { -webkit-text-size-adjust: 100%; text-size-adjust: 100%; }
```

Prevents iOS Safari's landscape auto-inflation of body copy. On dense
information layouts (the board table has ≥11 columns) the ~3% growth
breaks column widths.

## 7. Overscroll containment

`web/app/src/styles/globals.css`:

```css
body { overscroll-behavior: none; }
```

Without this, pulling past the top on iOS reveals a white ground
behind the app — jarring against the dark Nocturne ground, and reads
as a bug.

## Dev server binds `0.0.0.0`

Tailscale device testing requires the dev server to bind all
interfaces, not just `127.0.0.1`. `web/app/vite.config.ts`:

```ts
server: { host: "0.0.0.0", port: 3000, strictPort: true }
```

`strictPort: true` fails fast rather than silently rebinding to
`:3001` when `:3000` is taken — a rebind breaks the URL the user
already typed on their phone.

## PWA extras (deferred until Phase 4)

Add-to-home-screen behavior needs:

- `<meta name="apple-mobile-web-app-capable" content="yes">`
- `<meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">`
- `<meta name="theme-color" content="#161826">` (matches app background
  so the status bar blends)
- `manifest.json` with icons + `display=standalone`
- Service worker for offline degrade during flaky cellular

The first three are already in `web/app/index.html` (cheap, no
runtime cost). Manifest + service worker land with Phase 4 (live
draft PWA), not before — they earn their maintenance cost only when
the phone-first live-draft route ships.

## Test on the device, not the emulator

Chrome DevTools' iPhone emulator does **not** reproduce:

- The collapsing toolbar behavior (`dvh` vs `vh` looks identical in
  DevTools)
- Input focus zoom (font-size trap)
- Tap highlight color (already off in Chrome)
- Overscroll rubber-band

Every mobile-critical route MUST pass a real-device pass via
`http://<tailscale-hostname>:3000` before ship. No exceptions —
Chrome's emulator is a dev convenience, not a Safari substitute.
