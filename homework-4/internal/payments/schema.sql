CREATE TABLE
    IF NOT EXISTS accounts (
        user_id text PRIMARY KEY,
        balance bigint NOT NULL DEFAULT 0 CHECK (balance >= 0)
    );

CREATE TABLE
    IF NOT EXISTS inbox (
        message_id text PRIMARY KEY,
        order_id text NOT NULL,
        user_id text NOT NULL,
        amount bigint NOT NULL CHECK (amount > 0),
        received_at timestamptz NOT NULL DEFAULT now (),
        processed_at timestamptz
    );

CREATE TABLE
    IF NOT EXISTS payments (
        order_id text PRIMARY KEY,
        success boolean NOT NULL DEFAULT false
    );

CREATE TABLE
    IF NOT EXISTS outbox (
        id text PRIMARY KEY,
        order_id text NOT NULL UNIQUE REFERENCES payments (order_id),
        payload jsonb NOT NULL,
        created_at timestamptz NOT NULL DEFAULT now (),
        published_at timestamptz
    );