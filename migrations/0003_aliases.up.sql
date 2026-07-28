-- 0003_aliases.sql
--
-- Source-to-canonical identifier maps introduced by ADR-007. Adapter
-- packages (internal/data/{source}/) own reads and writes on these tables
-- via private helpers; domain aggregates never reference them.
--
-- The (source, source_id) primary key rejects duplicate mappings within
-- one source; a single canonical id may appear under multiple (source,
-- source_id) rows, which is the intended shape when a Player or League
-- is mirrored from more than one source.

CREATE TABLE player_source_ids (
    source     TEXT NOT NULL,
    source_id  TEXT NOT NULL,
    player_id  UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    PRIMARY KEY (source, source_id)
);

CREATE INDEX player_source_ids_player ON player_source_ids (player_id);

CREATE TABLE league_source_ids (
    source     TEXT NOT NULL,
    source_id  TEXT NOT NULL,
    league_id  UUID NOT NULL REFERENCES leagues(id) ON DELETE CASCADE,
    PRIMARY KEY (source, source_id)
);

CREATE INDEX league_source_ids_league ON league_source_ids (league_id);
