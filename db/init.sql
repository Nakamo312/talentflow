CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
    id       SERIAL PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL,
    is_admin BOOLEAN NOT NULL DEFAULT FALSE
);

-- Admin with random uncrackable bcrypt password
INSERT INTO users (username, password, is_admin) VALUES (
    'admin',
    crypt(gen_random_uuid()::text, gen_salt('bf', 12)),
    true
);

CREATE TABLE applicants (
    id          SERIAL PRIMARY KEY,
    full_name   TEXT NOT NULL,
    email       TEXT NOT NULL,
    phone       TEXT NOT NULL,
    position    TEXT NOT NULL,
    cv_filename TEXT NOT NULL,
    cv_uuid     UUID NOT NULL UNIQUE,
    created_at  TIMESTAMP DEFAULT NOW()
);

-- Seed the flag as user_id=1
INSERT INTO applicants (id, full_name, email, phone, position, cv_filename, cv_uuid)
VALUES (
    1,
    'LB{REDACTED}',
    'admin@talentflow.local',
    '+1-555-0100',
    'System Administrator',
    'admin_cv.docx',
    gen_random_uuid()
);

SELECT setval('applicants_id_seq', 1);
