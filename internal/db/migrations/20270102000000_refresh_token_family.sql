-- +goose Up
-- +goose StatementBegin
ALTER TABLE `refresh_tokens`
    ADD COLUMN `family_id` CHAR(36) NULL,
    ADD COLUMN `replaced_by_hash` VARCHAR(64) NULL,
    ADD COLUMN `revoked_at` DATETIME NULL,
    ADD KEY `idx_rt_family_id` (`family_id`);
-- +goose StatementEnd
---
-- +goose Down
-- +goose StatementBegin
ALTER TABLE `refresh_tokens`
    DROP KEY `idx_rt_family_id`,
    DROP COLUMN `family_id`,
    DROP COLUMN `replaced_by_hash`,
    DROP COLUMN `revoked_at`;
-- +goose StatementEnd
