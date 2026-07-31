import path from "node:path";
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import { tanstackRouter } from "@tanstack/router-plugin/vite";

// Vite config for the pigskin web app.
//
// - The dev server binds 0.0.0.0:3000 so an iPhone on the same Tailscale
//   tailnet can reach it as http://<tailscale-host>:3000. Same port used
//   in prod preview to keep the URL stable.
//
// - `/pigskin.v1.*/` requests are proxied to the pigskin Connect server
//   (default :8081). This puts the browser and the API on the same
//   origin, so connect-web calls never trigger a CORS preflight against
//   a backend that (deliberately) ships no CORS middleware.
const CONNECT_UPSTREAM =
  process.env.PIGSKIN_CONNECT_URL ?? "http://localhost:8081";

export default defineConfig({
  plugins: [
    tanstackRouter({
      target: "react",
      autoCodeSplitting: true,
      routesDirectory: "./src/routes",
      generatedRouteTree: "./src/routeTree.gen.ts",
    }),
    react(),
  ],
  resolve: {
    alias: {
      // Trailing slash on both key and value — matches tsconfig
      // `paths: { "@/*": ["./src/*"] }` shape. Without the slash on
      // the key, @rollup/plugin-alias does substring rather than
      // prefix matching and Vite 7's import analysis rejects it.
      // Alias character follows the org convention (@/ over ~/).
      "@/": path.resolve(__dirname, "./src") + "/",
    },
  },
  server: {
    host: "0.0.0.0",
    port: 3000,
    strictPort: true,
    proxy: {
      "/pigskin.v1.": {
        target: CONNECT_UPSTREAM,
        changeOrigin: true,
      },
    },
  },
  preview: {
    host: "0.0.0.0",
    port: 3000,
    strictPort: true,
  },
});
