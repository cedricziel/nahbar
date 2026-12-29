-- A supplement holds the trips that arrived after the month's statement was
-- submitted; that statement keeps its content.
ALTER TABLE travel_statements ADD COLUMN supplement BOOLEAN NOT NULL DEFAULT false;
