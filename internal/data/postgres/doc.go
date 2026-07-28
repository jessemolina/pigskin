// Package postgres holds the postgres-backed implementations of the
// domain repository interfaces (Reader / Writer / ReadWriter per ADR-003).
//
// Each aggregate has one file (season.go, player.go, league.go,
// playerlisting.go, draft.go). Constructors take a *sql.DB and a
// *slog.Logger and return concrete *XxxRepository types that satisfy the
// corresponding domain.ReadWriter interface structurally.
//
// SQL is hand-written with numbered placeholders. All statements use
// context-bound methods (QueryRowContext / QueryContext / ExecContext).
// Aggregate saves that span multiple tables (League, Draft) run inside
// a transaction.
package postgres
