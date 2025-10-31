CREATE TABLE IF NOT EXISTS todos (
         id TEXT PRIMARY KEY,
         doc TEXT NOT NULL,
         created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
