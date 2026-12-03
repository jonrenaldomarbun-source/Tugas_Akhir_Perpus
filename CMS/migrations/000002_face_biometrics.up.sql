-- Migrasi PostgreSQL untuk Fitur Login Pengenalan Wajah (Biometrik)
-- Tidak mengubah struktur tabel users yang sudah ada agar login email + password tetap aman.

CREATE TABLE IF NOT EXISTS user_face_biometrics (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    encrypted_embedding TEXT NOT NULL,
    key_version INT NOT NULL DEFAULT 1,
    sample_count INT NOT NULL DEFAULT 3,
    consent_given_at TIMESTAMPTZ NOT NULL,
    consent_version VARCHAR(32) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    failed_attempts INT NOT NULL DEFAULT 0,
    locked_until TIMESTAMPTZ,
    last_verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_face_biometrics_user_id ON user_face_biometrics (user_id);

CREATE TABLE IF NOT EXISTS biometric_auth_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    email VARCHAR(255) DEFAULT '',
    action VARCHAR(32) NOT NULL,
    status VARCHAR(32) NOT NULL,
    similarity_score DOUBLE PRECISION NOT NULL DEFAULT 0,
    liveness_passed BOOLEAN NOT NULL DEFAULT FALSE,
    failure_reason VARCHAR(255) DEFAULT '',
    ip_address VARCHAR(64) DEFAULT '',
    user_agent VARCHAR(512) DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_biometric_auth_logs_user_id ON biometric_auth_logs (user_id);
CREATE INDEX IF NOT EXISTS idx_biometric_auth_logs_email ON biometric_auth_logs (email);
CREATE INDEX IF NOT EXISTS idx_biometric_auth_logs_action ON biometric_auth_logs (action);
CREATE INDEX IF NOT EXISTS idx_biometric_auth_logs_created_at ON biometric_auth_logs (created_at);

