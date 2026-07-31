import type { Config } from "tailwindcss";

/**
 * pigskin Tailwind config — Nocturne tokens ported 1:1 from
 * web/mock/nocturne.css. Every color/space/radius/shadow value here
 * traces back to a `var(--*)` in the mock; the mock stays the source
 * of truth for the palette derivation (OKLCH lightness ramps,
 * accent hue rationale, elevation model).
 *
 * Deliberate deviations from Tailwind defaults:
 * - Colors follow Nocturne's 100→900 scale (light→dark). Tailwind's
 *   default 50→950 is not used, so `bg-neutral-500` here is Nocturne's
 *   mid-neutral, not Tailwind's.
 * - Spacing scale uses Nocturne's odd-fractional pixel values
 *   (2.8px increments) — dense on purpose. See mock readme.
 * - The `divider` color mixes with transparency via color-mix; Tailwind
 *   supports arbitrary values, so use `border-[color:var(--divider)]`
 *   where the semantic hairline is needed.
 */
const config: Config = {
  darkMode: "class",
  content: ["./index.html", "./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        bg: "#161826",
        surface: "#232532",
        text: "#e9e9ed",
        accent: {
          DEFAULT: "#9184d9",
          100: "#f5f4ff",
          200: "#e7e5fe",
          300: "#d2cefd",
          400: "#b5abfc",
          500: "#968ae0",
          600: "#796cbf",
          700: "#5d5294",
          800: "#423a6a",
          900: "#2b2741",
        },
        "accent-2": {
          DEFAULT: "#a7a1db",
          100: "#f5f4ff",
          200: "#e7e5fe",
          300: "#d2cefd",
          400: "#b5afe8",
          500: "#9690c9",
          600: "#7972a9",
          700: "#5c5783",
          800: "#423e5d",
          900: "#2b293a",
        },
        neutral: {
          100: "#f3f5fe",
          200: "#e4e7f5",
          300: "#cfd3e5",
          400: "#b2b6ca",
          500: "#9397ab",
          600: "#75798c",
          700: "#595d6c",
          800: "#3f424d",
          900: "#292b31",
        },
        section: {
          DEFAULT: "#262a60",
          glow: "#353b80",
          ghost: "#4c5397",
        },
      },
      fontFamily: {
        sans: ['"Inter"', "system-ui", "sans-serif"],
        heading: ['"Inter"', "system-ui", "sans-serif"],
      },
      fontWeight: {
        heading: "500",
      },
      spacing: {
        // Nocturne scale — 2.8px baseline. Named 1..8 to match --space-N.
        "n1": "2.8px",
        "n2": "5.6px",
        "n3": "8.4px",
        "n4": "11.2px",
        "n6": "16.8px",
        "n8": "22.4px",
      },
      borderRadius: {
        sm: "4px",
        md: "8px",
        lg: "14px",
      },
      boxShadow: {
        // Dark-theme elevation — hairline edge + ambient darkness.
        sm: "0 0 0 1px #3f424d",
        md: "0 0 0 1px #595d6c, 0 6px 18px rgba(0,0,0,0.55)",
        lg: "0 0 0 1px #9397ab, 0 16px 40px rgba(0,0,0,0.65)",
      },
      fontSize: {
        // Nocturne's h1–h6 scale, exposed as `text-h1`..`text-h6` so
        // markup reaches for semantic names, not raw pixel sizes.
        h1: ["42px", { lineHeight: "1.12", letterSpacing: "-0.015em" }],
        h2: ["32px", { lineHeight: "1.12", letterSpacing: "-0.015em" }],
        h3: ["25px", { lineHeight: "1.12", letterSpacing: "-0.015em" }],
        h4: ["20px", { lineHeight: "1.12", letterSpacing: "-0.015em" }],
        h5: ["16px", { lineHeight: "1.12", letterSpacing: "-0.015em" }],
        // h6 is the eyebrow — uppercase, tracked, small.
        h6: ["13px", { lineHeight: "1.12", letterSpacing: "0.08em" }],
      },
    },
  },
  plugins: [],
};

export default config;
