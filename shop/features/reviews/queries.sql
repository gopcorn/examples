-- name: UpsertReview :exec
INSERT INTO reviews (product_id, author, stars, comment)
VALUES ($1, $2, $3, $4)
ON CONFLICT (product_id, author)
DO UPDATE SET stars = EXCLUDED.stars, comment = EXCLUDED.comment;

-- name: ListReviews :many
SELECT author, stars, comment FROM reviews WHERE product_id = $1 ORDER BY author;

-- name: ReviewStats :one
SELECT count(*) AS total, coalesce(avg(stars), 0)::float8 AS average
FROM reviews WHERE product_id = $1;

-- name: GetReview :one
SELECT * FROM reviews WHERE product_id = $1 AND author = $2;

-- name: DeleteReview :execrows
DELETE FROM reviews WHERE product_id = $1 AND author = $2;
