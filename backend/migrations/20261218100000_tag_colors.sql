-- +goose Up

-- The color of a tag, a "#rrggbb" string the user picked. NULL means the tag has no color of its
-- own and shows in the default tag color.
ALTER TABLE tags ADD COLUMN color TEXT;
ALTER TABLE tags ADD CONSTRAINT tags_color_format CHECK (color IS NULL OR color ~ '^#[0-9a-f]{6}$');

-- +goose Down

ALTER TABLE tags DROP CONSTRAINT tags_color_format;
ALTER TABLE tags DROP COLUMN color;
