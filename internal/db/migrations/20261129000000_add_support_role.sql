-- +goose Up
-- +goose StatementBegin
ALTER TABLE `users`
MODIFY COLUMN `role` ENUM('admin', 'user', 'support') NOT NULL DEFAULT 'user';
-- +goose StatementEnd
---
-- +goose Down
-- +goose StatementBegin
UPDATE `users`
SET `role` = 'user'
WHERE `role` = 'support';
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE `users`
MODIFY COLUMN `role` ENUM('admin', 'user') NOT NULL DEFAULT 'user';
-- +goose StatementEnd