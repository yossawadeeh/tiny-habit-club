-- What the club and goal items of the feed say (task 022): the changed
-- fields, or the goal as it was set. A snapshot written with the item, so the
-- item keeps reading the same after the club changes again. NULL for check-ins.
ALTER TABLE activities ADD COLUMN data JSONB;
