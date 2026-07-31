import { createClient, type Client } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import {
  BoardsService,
  LeaguesService,
  HealthService,
} from "@/gen/pigskin/v1/pigskin_pb.js";

// Same-origin transport. The Vite dev server proxies /pigskin.v1.* to
// the pigskin Connect server (see vite.config.ts). In production the
// SPA is served alongside the API behind whatever the eventual edge
// is, so same-origin holds there too — no envvar to plumb per env.
const transport = createConnectTransport({
  baseUrl: "/",
});

export const boardsClient: Client<typeof BoardsService> = createClient(
  BoardsService,
  transport,
);

export const leaguesClient: Client<typeof LeaguesService> = createClient(
  LeaguesService,
  transport,
);

export const healthClient: Client<typeof HealthService> = createClient(
  HealthService,
  transport,
);
