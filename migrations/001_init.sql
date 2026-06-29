-- Banking service schema. Idempotent so it can run on every startup.
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL PRIMARY KEY,
    username      VARCHAR(64)  NOT NULL UNIQUE,
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT         NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS accounts (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    balance    NUMERIC(18,2) NOT NULL DEFAULT 0 CHECK (balance >= 0),
    currency   CHAR(3)       NOT NULL DEFAULT 'RUB',
    created_at TIMESTAMPTZ   NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounts_user_id ON accounts(user_id);

CREATE TABLE IF NOT EXISTS cards (
    id          BIGSERIAL PRIMARY KEY,
    account_id  BIGINT      NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    number_enc  TEXT        NOT NULL,
    expiry_enc  TEXT        NOT NULL,
    cvv_hash    TEXT        NOT NULL,
    number_hmac TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_cards_account_id ON cards(account_id);

CREATE TABLE IF NOT EXISTS transactions (
    id            BIGSERIAL PRIMARY KEY,
    account_id    BIGINT        NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    to_account_id BIGINT        REFERENCES accounts(id) ON DELETE SET NULL,
    amount        NUMERIC(18,2) NOT NULL,
    type          VARCHAR(32)   NOT NULL,
    description   TEXT          NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_transactions_account_id ON transactions(account_id);
CREATE INDEX IF NOT EXISTS idx_transactions_created_at ON transactions(created_at);

CREATE TABLE IF NOT EXISTS credits (
    id              BIGSERIAL PRIMARY KEY,
    user_id         BIGINT        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_id      BIGINT        NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    principal       NUMERIC(18,2) NOT NULL,
    rate            NUMERIC(6,2)  NOT NULL,
    term_months     INT           NOT NULL,
    monthly_payment NUMERIC(18,2) NOT NULL,
    status          VARCHAR(16)   NOT NULL DEFAULT 'active',
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_credits_user_id ON credits(user_id);

CREATE TABLE IF NOT EXISTS payment_schedules (
    id             BIGSERIAL PRIMARY KEY,
    credit_id      BIGINT        NOT NULL REFERENCES credits(id) ON DELETE CASCADE,
    payment_no     INT           NOT NULL,
    due_date       TIMESTAMPTZ   NOT NULL,
    amount         NUMERIC(18,2) NOT NULL,
    principal_part NUMERIC(18,2) NOT NULL,
    interest_part  NUMERIC(18,2) NOT NULL,
    penalty        NUMERIC(18,2) NOT NULL DEFAULT 0,
    paid           BOOLEAN       NOT NULL DEFAULT FALSE,
    paid_at        TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_schedules_credit_id ON payment_schedules(credit_id);
CREATE INDEX IF NOT EXISTS idx_schedules_due ON payment_schedules(due_date) WHERE paid = FALSE;
