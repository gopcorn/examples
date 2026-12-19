-- A later change: reviews can have a comment.
ALTER TABLE reviews ADD COLUMN comment text NOT NULL DEFAULT '';
