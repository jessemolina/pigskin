import { createRootRoute, Link, Outlet } from "@tanstack/react-router";
import { TanStackRouterDevtools } from "@tanstack/router-devtools";

// Root layout — mobile shell.
//
// The header pads to safe-area-inset-top so the Dynamic Island / status
// bar never clips the brand mark on iPhone 15 Pro. Body content gets
// safe-area-inset-bottom padding so any future sticky action bar sits
// clear of the home indicator.
export const Route = createRootRoute({
  component: RootLayout,
});

function RootLayout() {
  return (
    <div className="flex min-h-dvh flex-col bg-bg text-text">
      <header
        className="flex items-center gap-n4 border-b border-transparent px-n4 py-n3"
        style={{ paddingTop: "max(env(safe-area-inset-top), 11.2px)" }}
      >
        <Link
          to="/"
          className="text-[18px] font-medium tracking-tight text-text hover:text-accent"
        >
          pigskin
        </Link>
        <nav className="flex items-center gap-n4 text-sm">
          <Link
            to="/boards/$scope"
            params={{ scope: "tacos" }}
            className="text-text/70 hover:text-accent [&.active]:text-accent"
          >
            tacos
          </Link>
          <Link
            to="/boards/$scope"
            params={{ scope: "fratasy" }}
            className="text-text/70 hover:text-accent [&.active]:text-accent"
          >
            fratasy
          </Link>
        </nav>
      </header>

      <main
        className="flex-1"
        style={{ paddingBottom: "env(safe-area-inset-bottom)" }}
      >
        <Outlet />
      </main>

      {import.meta.env.DEV ? <TanStackRouterDevtools position="bottom-right" /> : null}
    </div>
  );
}
