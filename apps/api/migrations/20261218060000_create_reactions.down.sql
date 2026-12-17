DELETE FROM activities WHERE type = 'reaction';
ALTER TABLE activities DROP CONSTRAINT activities_reaction_refs;
DROP INDEX activities_reaction_uniq;
ALTER TABLE activities DROP COLUMN reaction_id;
DROP TABLE reactions;
