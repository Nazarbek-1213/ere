DO $$ BEGIN
    CREATE TYPE user_status AS ENUM ('librarian', 'reader');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

CREATE TABLE IF NOT EXISTS books (
    id         SERIAL PRIMARY KEY,
    title      TEXT NOT NULL,
    author     TEXT NOT NULL,
    count      INT NOT NULL DEFAULT 1 CHECK (count >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS users (
    id         SERIAL PRIMARY KEY,
    name       TEXT NOT NULL,
    username   TEXT NOT NULL UNIQUE,
    role       user_status NOT NULL DEFAULT 'reader',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS loans (
    id            SERIAL PRIMARY KEY,
    book_id       INT NOT NULL REFERENCES books(id),
    reader_id     INT NOT NULL REFERENCES users(id),
    librarian_id  INT NOT NULL REFERENCES users(id),
    given_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    duration_days INT NOT NULL CHECK (duration_days > 0),
    returned_at   TIMESTAMPTZ
);