import { createFileRoute, redirect } from "@tanstack/react-router";

// Index route — pigskin's default surface is a board. Redirect to
// tacos (the primary league) rather than render a splash.
export const Route = createFileRoute("/")({
  beforeLoad: () => {
    throw redirect({ to: "/boards/$scope", params: { scope: "tacos" } });
  },
});
