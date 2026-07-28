-- Rollback for 0002_planning. Drops in reverse dependency order.

DROP TABLE IF EXISTS draft_picks;
DROP TABLE IF EXISTS drafts;
DROP TABLE IF EXISTS player_listings;
DROP TABLE IF EXISTS teams;
DROP TABLE IF EXISTS leagues;
DROP TABLE IF EXISTS players;
DROP INDEX IF EXISTS seasons_only_one_current;
DROP TABLE IF EXISTS seasons;
