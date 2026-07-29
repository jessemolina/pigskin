-- Rollback for 0002_planning. Drops in reverse dependency order.

DROP TABLE IF EXISTS league_source_ids;
DROP TABLE IF EXISTS draft_picks;
DROP TABLE IF EXISTS drafts;
DROP TABLE IF EXISTS player_listings;
DROP TABLE IF EXISTS teams;
DROP TABLE IF EXISTS leagues;
