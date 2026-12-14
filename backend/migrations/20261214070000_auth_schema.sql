-- +goose Up

CREATE TYPE sign_in_provider AS ENUM ('password', 'google', 'apple', 'microsoft', 'github');

-- A way for a user to sign in. A user can have several. A password identity holds the password
-- hash, and its subject is the lowercase email. A social identity holds the provider's user ID.
CREATE TABLE identities (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    user_id UUID NOT NULL REFERENCES users(id),
    provider SIGN_IN_PROVIDER NOT NULL,
    subject TEXT NOT NULL,
    email TEXT NOT NULL,
    is_email_verified BOOLEAN NOT NULL DEFAULT FALSE,
    password_hash TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT identities_password_has_hash CHECK (
        (provider = 'password') = (password_hash IS NOT NULL)
    )
);

CREATE UNIQUE INDEX identities_subject_key ON identities (provider, subject)
WHERE deleted_at IS NULL;
CREATE INDEX identities_user_id_idx ON identities (user_id);

-- A signed-in client. The token itself is never stored, only its SHA-256 hash. Signing out sets
-- deleted_at.
CREATE TABLE sessions (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    user_id UUID NOT NULL REFERENCES users(id),
    token_hash BYTEA NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    last_used_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    user_agent TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX sessions_token_hash_key ON sessions (token_hash);
CREATE INDEX sessions_user_id_idx ON sessions (user_id);

CREATE TRIGGER identities_set_updated_at BEFORE UPDATE ON identities
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER sessions_set_updated_at BEFORE UPDATE ON sessions
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down

DROP TABLE sessions;
DROP TABLE identities;

DROP TYPE SIGN_IN_PROVIDER;
