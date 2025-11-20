-- name: CreateUrl :one
INSERT INTO urls (url, short_code, access_count, created_at, updated_at) 
VALUES ($1, $2, 0, NOW(), NOW())
RETURNING *;

-- name: GetUrlByShortCode :one
SELECT * FROM urls WHERE short_code = $1;

-- name: UpdateUrlGeneral :one
UPDATE urls
SET
    url = $2,
    updated_at = NOW()
WHERE short_code = $1
RETURNING *;

-- name: DeleteUrl :exec
DELETE FROM urls
WHERE short_code = $1;

-- name: IncrementAccessCount :one
UPDATE urls
SET
    access_count = access_count + 1,
    updated_at = NOW()
WHERE short_code = $1
RETURNING *;