-- +goose Up

-- A social sign-in in progress, from the client's request to the client's exchange of the one-time
-- code for a session. The state and the code are stored only as SHA-256 hashes. A row is claimed
-- once when the provider calls back, and deleted once when the client exchanges its code.
CREATE TABLE oauth_flows (
    state_hash BYTEA PRIMARY KEY,
    provider SIGN_IN_PROVIDER NOT NULL,
    provider_verifier TEXT NOT NULL,
    nonce TEXT NOT NULL,
    redirect_uri TEXT NOT NULL,
    client_challenge TEXT NOT NULL,
    time_zone TEXT NOT NULL DEFAULT '',
    claimed_at TIMESTAMPTZ,
    exchange_hash BYTEA,
    user_id UUID REFERENCES users(id),
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX oauth_flows_exchange_hash_key ON oauth_flows (exchange_hash)
WHERE exchange_hash IS NOT NULL;
CREATE INDEX oauth_flows_expires_at_idx ON oauth_flows (expires_at);

-- +goose Down

DROP TABLE oauth_flows;
