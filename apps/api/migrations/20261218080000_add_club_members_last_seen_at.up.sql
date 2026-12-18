-- Last seen (task 042, F11, US-11.1 AC5, RT-W13): when the member's last
-- connection to the club page closed. On the membership row, not a table of
-- its own: a member who leaves keeps the row (left_at) but gets no more
-- updates, and joining again starts a new row with none. NULL = not seen
-- since this column was added.
ALTER TABLE club_members ADD COLUMN last_seen_at TIMESTAMPTZ;
