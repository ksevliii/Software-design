CREATE TABLE
    IF NOT EXISTS orders (
        id text PRIMARY KEY,
        user_id text NOT NULL,
        amount bigint NOT NULL CHECK (amount > 0),
        description text NOT NULL,
        status text NOT NULL DEFAULT 'NEW' CHECK (status IN ('NEW', 'FINISHED', 'CANCELLED'))
    );

CREATE INDEX IF NOT EXISTS orders_user_id_idx ON orders (user_id);

CREATE TABLE
    IF NOT EXISTS outbox (
        id text PRIMARY KEY,
        order_id text NOT NULL REFERENCES orders (id),
        payload jsonb NOT NULL,
        created_at timestamptz NOT NULL DEFAULT now (),
        published_at timestamptz
    );