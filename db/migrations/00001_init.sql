-- +goose Up
CREATE TABLE users (
    id bigserial PRIMARY KEY,
    public_id uuid NOT NULL DEFAULT gen_random_uuid (),
    email text NOT NULL,
    display_name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT users_public_id_key UNIQUE (public_id),
    CONSTRAINT users_email_key UNIQUE (email)
);

CREATE TABLE roles (
    id bigserial PRIMARY KEY,
    code text NOT NULL,
    name text NOT NULL,
    CONSTRAINT roles_code_key UNIQUE (code)
);

CREATE TABLE user_roles (
    user_id bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role_id bigint NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

INSERT INTO roles (code, name)
VALUES ('admin', 'Administrator'),
    ('viewer', 'Viewer');

-- +goose Down
DROP TABLE user_roles;

DROP TABLE roles;

DROP TABLE users;
