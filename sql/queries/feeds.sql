-- name: CreateFeed :exec
INSERT INTO feeds(id, created_at, updated_at, name,url,user_id)
VALUES (?, ?, ?, ?, ?, ?);


-- name: GetFeed :one
SELECT * FROM feeds
WHERE id = ?;

-- name: GetAllFeeds :many
SELECT * FROM feeds;


-- name: GetNextFeedToFetch :one

SELECT * FROM feeds
ORDER BY last_fetched_at IS NOT NULL ASC
LIMIT 1;



-- name: MarkFeedFetched :exec
UPDATE feeds
SET
    last_fetched_at = NOW(),
    updated_at = NOW()
WHERE id = ?; 