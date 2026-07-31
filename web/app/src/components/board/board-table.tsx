import { useMemo, useState } from "react";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "~/components/ui/table";
import { Badge } from "~/components/ui/badge";
import type { BoardRow } from "~/gen/pigskin/v1/pigskin_pb.js";
import { cn } from "~/lib/cn";

type SortKey =
  | "rank_ecr"
  | "adp"
  | "projected_points"
  | "vor"
  | "league_rank";

interface Column {
  key: SortKey | "player" | "pos" | "team" | "bye" | "tier" | "source";
  label: string;
  sortable?: boolean;
  align?: "left" | "right";
  // Primary columns stick to the left on mobile — the ones you MUST
  // see to make a pick. Secondary columns scroll horizontally.
  primary?: boolean;
}

const COLUMNS: Column[] = [
  { key: "rank_ecr", label: "Rk", sortable: true, align: "right", primary: true },
  { key: "player", label: "Player", primary: true },
  { key: "pos", label: "Pos", primary: true },
  { key: "team", label: "Team" },
  { key: "bye", label: "Bye", align: "right" },
  { key: "adp", label: "ADP", sortable: true, align: "right" },
  { key: "projected_points", label: "Proj", sortable: true, align: "right" },
  { key: "vor", label: "VOR", sortable: true, align: "right" },
  { key: "league_rank", label: "Lg Rk", sortable: true, align: "right" },
  { key: "tier", label: "Tier", align: "right" },
  { key: "source", label: "Src" },
];

interface BoardTableProps {
  rows: BoardRow[];
}

export function BoardTable({ rows }: BoardTableProps) {
  const [sortKey, setSortKey] = useState<SortKey>("rank_ecr");
  const [sortDir, setSortDir] = useState<"asc" | "desc">("asc");

  const sorted = useMemo(() => {
    const copy = [...rows];
    copy.sort((a, b) => {
      const av = a[fieldFor(sortKey)] as number;
      const bv = b[fieldFor(sortKey)] as number;
      // Zero-valued numerics (e.g. undrafted ADP, no league_rank) fall
      // to the end regardless of sort direction — the market's silence
      // is not signal, it's absence.
      if (!av && !bv) return 0;
      if (!av) return 1;
      if (!bv) return -1;
      return sortDir === "asc" ? av - bv : bv - av;
    });
    return copy;
  }, [rows, sortKey, sortDir]);

  const toggleSort = (key: SortKey) => {
    if (sortKey === key) {
      setSortDir((d) => (d === "asc" ? "desc" : "asc"));
    } else {
      setSortKey(key);
      // Higher-is-better fields default to descending; rank-ish fields
      // default to ascending (rank 1 is best).
      setSortDir(
        key === "projected_points" || key === "vor" ? "desc" : "asc",
      );
    }
  };

  return (
    <Table>
      <TableHeader>
        <TableRow>
          {COLUMNS.map((col) => {
            const active = col.sortable && col.key === sortKey;
            return (
              <TableHead
                key={col.key}
                className={cn(
                  col.align === "right" && "text-right",
                  col.sortable && "cursor-pointer select-none hover:text-accent",
                  active && "text-accent",
                )}
                onClick={
                  col.sortable
                    ? () => toggleSort(col.key as SortKey)
                    : undefined
                }
              >
                {col.label}
                {active ? (sortDir === "asc" ? " ↑" : " ↓") : ""}
              </TableHead>
            );
          })}
        </TableRow>
      </TableHeader>
      <TableBody>
        {sorted.map((row) => (
          <TableRow key={row.playerId}>
            <TableCell className="text-right tabular-nums text-text/60">
              {row.rankEcr.toFixed(0)}
            </TableCell>
            <TableCell className="font-medium">{row.fullName}</TableCell>
            <TableCell>
              <span className="text-text/70">{row.position}</span>
              {row.positionRank ? (
                <span className="text-text/40 ml-1 text-xs tabular-nums">
                  {row.positionRank}
                </span>
              ) : null}
            </TableCell>
            <TableCell className="text-text/60">{row.nflTeam}</TableCell>
            <TableCell className="text-right tabular-nums text-text/60">
              {row.byeWeek || "—"}
            </TableCell>
            <TableCell className="text-right tabular-nums">
              {row.adp ? row.adp.toFixed(1) : "—"}
            </TableCell>
            <TableCell className="text-right tabular-nums">
              {row.projectedPoints ? row.projectedPoints.toFixed(1) : "—"}
            </TableCell>
            <TableCell
              className={cn(
                "text-right tabular-nums",
                row.vor > 0 && "text-accent",
                row.vor < 0 && "text-text/40",
              )}
            >
              {row.vor ? (row.vor > 0 ? "+" : "") + row.vor.toFixed(1) : "—"}
            </TableCell>
            <TableCell className="text-right tabular-nums">
              {row.leagueRank || "—"}
            </TableCell>
            <TableCell className="text-right tabular-nums text-text/60">
              {row.numericTier || "—"}
            </TableCell>
            <TableCell>
              <SourceBadge source={row.projectedPointsSource} />
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}

function fieldFor(key: SortKey): keyof BoardRow {
  switch (key) {
    case "rank_ecr":
      return "rankEcr";
    case "adp":
      return "adp";
    case "projected_points":
      return "projectedPoints";
    case "vor":
      return "vor";
    case "league_rank":
      return "leagueRank";
  }
}

function SourceBadge({ source }: { source: string }) {
  if (!source) return null;
  if (source === "computed") return <Badge variant="accent">computed</Badge>;
  if (source === "estimated") return <Badge variant="neutral">estimated</Badge>;
  // Any other string flows through so unexpected server values are visible
  // rather than silently swallowed.
  return <Badge variant="outline">{source}</Badge>;
}
