import { createFileRoute, useRouter } from "@tanstack/react-router";
import { create } from "@bufbuild/protobuf";
import { boardsClient } from "~/lib/connect";
import {
  GetBoardRequestSchema,
  type GetBoardResponse,
} from "~/gen/pigskin/v1/pigskin_pb.js";
import { BoardTable } from "~/components/board/board-table";
import { Button } from "~/components/ui/button";
import { Skeleton } from "~/components/ui/skeleton";
import { ConnectError, Code } from "@connectrpc/connect";

export const Route = createFileRoute("/boards/$scope")({
  loader: async ({ params }): Promise<GetBoardResponse> => {
    const req = create(GetBoardRequestSchema, { scope: params.scope });
    return await boardsClient.getBoard(req);
  },
  errorComponent: BoardError,
  pendingComponent: BoardPending,
  component: BoardView,
});

function BoardView() {
  const data = Route.useLoaderData();
  const { scope } = Route.useParams();
  const meta = data.meta;

  if (!data.rows.length) {
    return <EmptyState scope={scope} />;
  }

  return (
    <div className="mx-auto flex max-w-screen-2xl flex-col gap-n4 px-n4 pt-n4">
      <header className="flex flex-wrap items-baseline gap-n4">
        <h1 className="text-h3 font-medium">
          {meta?.league?.name ?? scope}
        </h1>
        <span className="text-h6 uppercase text-text/60">
          {formatOf(meta?.format ?? 0)}
        </span>
        <span className="ml-auto tabular-nums text-sm text-text/60">
          {data.rows.length} rows
        </span>
      </header>
      <hr className="hr-fade" />
      <BoardTable rows={data.rows} />
    </div>
  );
}

function BoardPending() {
  return (
    <div className="mx-auto flex max-w-screen-2xl flex-col gap-n4 px-n4 pt-n4">
      <Skeleton className="h-8 w-56" />
      <hr className="hr-fade" />
      <div className="flex flex-col gap-n2">
        {Array.from({ length: 12 }).map((_, i) => (
          <Skeleton key={i} className="h-6 w-full" />
        ))}
      </div>
    </div>
  );
}

function BoardError({ error }: { error: unknown }) {
  const router = useRouter();
  const { scope } = Route.useParams();
  const { title, body } = describeError(error, scope);
  return (
    <div className="mx-auto flex max-w-lg flex-col gap-n3 px-n4 pt-n8">
      <h2 className="text-h4 font-medium">{title}</h2>
      <p className="text-sm text-text/70">{body}</p>
      <div>
        <Button
          variant="ghost"
          onClick={() => router.invalidate()}
        >
          Retry
        </Button>
      </div>
    </div>
  );
}

function EmptyState({ scope }: { scope: string }) {
  return (
    <div className="mx-auto flex max-w-lg flex-col gap-n3 px-n4 pt-n8">
      <h2 className="text-h4 font-medium">No rows for {scope}</h2>
      <p className="text-sm text-text/70">
        The board fetched cleanly, but returned zero rows. Try syncing —
        <code className="ml-1 rounded bg-white/5 px-1.5 py-0.5 text-xs">
          POST /admin/sync
        </code>
      </p>
    </div>
  );
}

function describeError(
  err: unknown,
  scope: string,
): { title: string; body: string } {
  if (err instanceof ConnectError) {
    if (err.code === Code.NotFound) {
      // Backend returns NotFound only when a known league scope
      // (tacos, fratasy) has no persisted League row yet — the
      // handler tells operators verbatim what to run.
      return {
        title: `${scope} not synced`,
        body: err.rawMessage,
      };
    }
    return {
      title: `Backend error (${err.code})`,
      body: err.rawMessage,
    };
  }
  if (err instanceof Error) {
    return { title: "Cannot reach pigskin", body: err.message };
  }
  return { title: "Unknown error", body: "Something went wrong." };
}

function formatOf(f: number): string {
  switch (f) {
    case 1:
      return "PPR";
    case 2:
      return "Half PPR";
    case 3:
      return "Standard";
    default:
      return "—";
  }
}
