-- A later change: a review can have a comment. Migrations only go forward.
ALTER TABLE reviews ADD COLUMN comment text NOT NULL DEFAULT '';
