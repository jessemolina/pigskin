-- Rollback for 0001_core. Drops in reverse dependency order.

DROP TABLE IF EXISTS player_source_ids;
DROP TABLE IF EXISTS players;
DROP INDEX IF EXISTS seasons_only_one_current;
DROP TABLE IF EXISTS seasons;
