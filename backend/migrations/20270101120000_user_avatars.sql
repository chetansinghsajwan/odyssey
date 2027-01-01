-- +goose Up

-- A user's profile picture. The file lives in the receipt store under avatar_key, a key the server
-- generates. The three columns are set together or not at all.
ALTER TABLE users
ADD COLUMN avatar_key UUID,
ADD COLUMN avatar_content_type TEXT,
ADD COLUMN avatar_size_bytes INTEGER,
ADD CONSTRAINT users_avatar_all_or_none CHECK (
    (avatar_key IS NULL) = (avatar_content_type IS NULL)
    AND (avatar_key IS NULL) = (avatar_size_bytes IS NULL)
),
ADD CONSTRAINT users_avatar_type CHECK (avatar_content_type IN ('image/jpeg', 'image/png')),
ADD CONSTRAINT users_avatar_size CHECK (avatar_size_bytes > 0);

-- +goose Down

ALTER TABLE users
DROP COLUMN avatar_key,
DROP COLUMN avatar_content_type,
DROP COLUMN avatar_size_bytes;
