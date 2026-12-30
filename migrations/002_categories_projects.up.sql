CREATE TABLE categories (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name TEXT NOT NULL CHECK (btrim(name) <> '')
);

CREATE UNIQUE INDEX categories_name_key ON categories (lower(name));

CREATE TABLE projects (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id BIGINT NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    category_id BIGINT NOT NULL REFERENCES categories (id) ON DELETE RESTRICT,
    name TEXT NOT NULL CHECK (btrim(name) <> ''),
    description TEXT NOT NULL,
    test_url TEXT NOT NULL CHECK (test_url ~* '^https?://'),
    rules TEXT NOT NULL,
    accepts_reports BOOLEAN NOT NULL DEFAULT TRUE,
    testing_starts_on DATE NOT NULL,
    testing_ends_on DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT projects_testing_period CHECK (testing_ends_on > testing_starts_on)
);

CREATE INDEX projects_owner_id_idx ON projects (owner_id);
CREATE INDEX projects_category_id_idx ON projects (category_id);
CREATE INDEX projects_created_at_idx ON projects (created_at DESC, id DESC) WHERE deleted_at IS NULL;
