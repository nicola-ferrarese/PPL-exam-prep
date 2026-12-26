-- +goose Up
-- NULL when the explanation has no image.
ALTER TABLE questions ADD COLUMN explanation_image_path TEXT;
ALTER TABLE questions ADD COLUMN explanation_image_alt TEXT;

-- +goose Down
ALTER TABLE questions DROP COLUMN explanation_image_alt;
ALTER TABLE questions DROP COLUMN explanation_image_path;
