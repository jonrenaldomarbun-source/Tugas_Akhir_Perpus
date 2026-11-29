-- Rollback migrasi sistem autentikasi
DROP TABLE IF EXISTS password_reset_tokens;
DROP TABLE IF EXISTS email_verification_tokens;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS oauth_accounts;

DROP INDEX IF EXISTS idx_users_user_type;

ALTER TABLE users
    DROP COLUMN IF EXISTS is_active,
    DROP COLUMN IF EXISTS is_email_verified,
    DROP COLUMN IF EXISTS unit_kerja,
    DROP COLUMN IF EXISTS user_type;

