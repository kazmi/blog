CREATE TABLE IF NOT EXISTS posts (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id uuid NOT NULL REFERENCES users(id),
    title text NOT NULL,
    slug text NOT NULL UNIQUE,
    body text NOT NULL,
    tags text[] NOT NULL DEFAULT '{}',
    published_at timestamptz,
    deleted_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX posts_user_id_idx ON posts (user_id);
