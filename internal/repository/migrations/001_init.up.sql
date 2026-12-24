CREATE TABLE IF NOT EXISTS gm_users (
 id bigserial PRIMARY KEY, login text UNIQUE NOT NULL, hash text NOT NULL,
 balance numeric NOT NULL DEFAULT 0 CHECK(balance>=0),
 withdrawn numeric NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS gm_orders (
 number text PRIMARY KEY, owner bigint NOT NULL REFERENCES gm_users,
 uploaded_at timestamptz NOT NULL DEFAULT now(),
 status text NOT NULL DEFAULT 'NEW', accrual numeric CHECK(accrual>=0),
 due timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS gm_pending ON gm_orders(due) WHERE status IN ('NEW','PROCESSING');
CREATE INDEX IF NOT EXISTS gm_owner ON gm_orders(owner,uploaded_at);
CREATE TABLE IF NOT EXISTS gm_withdrawals (
 owner bigint NOT NULL REFERENCES gm_users, number text NOT NULL,
 amount numeric NOT NULL CHECK(amount>0), processed_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS gm_history ON gm_withdrawals(owner,processed_at);
