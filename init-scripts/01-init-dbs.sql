-- =====================================================================
-- Reddit-clone: database-per-service bootstrap.
--
-- This file is executed once by the official postgres image on first
-- start (mounted into /docker-entrypoint-initdb.d). It creates the eight
-- logically isolated databases required by the microservices and the
-- schema each service owns exclusively.
--
-- Rationale: one shared PostgreSQL engine, one database per service.
-- No service ever queries another service's tables.
-- =====================================================================

-- ---------------------------------------------------------------------
-- 1. auth-service
-- ---------------------------------------------------------------------
CREATE DATABASE auth_db;
\connect auth_db

CREATE TABLE users (
    id            UUID PRIMARY KEY,
    username      TEXT NOT NULL UNIQUE,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ---------------------------------------------------------------------
-- 2. subreddit-service
-- ---------------------------------------------------------------------
CREATE DATABASE subreddit_db;
\connect subreddit_db

CREATE TABLE subreddits (
    id          UUID PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    creator_id  UUID NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE memberships (
    subreddit_id UUID NOT NULL REFERENCES subreddits (id) ON DELETE CASCADE,
    user_id      UUID NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (subreddit_id, user_id)
);

CREATE INDEX idx_memberships_user ON memberships (user_id);

-- ---------------------------------------------------------------------
-- 3. post-service
-- ---------------------------------------------------------------------
CREATE DATABASE post_db;
\connect post_db

CREATE TABLE posts (
    id           UUID PRIMARY KEY,
    subreddit_id UUID NOT NULL,
    author_id    UUID NOT NULL,
    title        TEXT NOT NULL,
    content      TEXT NOT NULL DEFAULT '',
    url          TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_posts_subreddit ON posts (subreddit_id, created_at DESC);
CREATE INDEX idx_posts_author ON posts (author_id);

-- ---------------------------------------------------------------------
-- 4. comment-service
-- ---------------------------------------------------------------------
CREATE DATABASE comment_db;
\connect comment_db

CREATE TABLE comments (
    id         UUID PRIMARY KEY,
    post_id    UUID NOT NULL,
    parent_id  UUID REFERENCES comments (id) ON DELETE CASCADE,
    author_id  UUID NOT NULL,
    content    TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_comments_post ON comments (post_id, created_at ASC);
CREATE INDEX idx_comments_parent ON comments (parent_id);

-- ---------------------------------------------------------------------
-- 5. vote-service
-- ---------------------------------------------------------------------
CREATE DATABASE vote_db;
\connect vote_db

CREATE TABLE votes (
    target_type TEXT NOT NULL CHECK (target_type IN ('post', 'comment')),
    target_id   UUID NOT NULL,
    user_id     UUID NOT NULL,
    direction   SMALLINT NOT NULL CHECK (direction IN (-1, 0, 1)),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (target_type, target_id, user_id)
);

CREATE INDEX idx_votes_target ON votes (target_type, target_id);

-- ---------------------------------------------------------------------
-- 6. notification-service
-- ---------------------------------------------------------------------
CREATE DATABASE notification_db;
\connect notification_db

CREATE TABLE notifications (
    id          UUID PRIMARY KEY,
    user_id     UUID NOT NULL,
    actor_id    UUID,
    type        TEXT NOT NULL,
    message     TEXT NOT NULL,
    target_type TEXT,
    target_id   UUID,
    is_read     BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_notifications_user ON notifications (user_id, created_at DESC);

-- ---------------------------------------------------------------------
-- 7. media-service
-- ---------------------------------------------------------------------
CREATE DATABASE media_db;
\connect media_db

CREATE TABLE media (
    id         UUID PRIMARY KEY,
    user_id    UUID NOT NULL,
    filename   TEXT NOT NULL UNIQUE,
    filepath   TEXT NOT NULL,
    mime_type  TEXT NOT NULL DEFAULT '',
    size       BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_media_user ON media (user_id);

-- ---------------------------------------------------------------------
-- 8. api-gateway
-- ---------------------------------------------------------------------
-- The api-gateway is a stateless reverse proxy today, but the platform
-- reserves an isolated database for it (future rate-limit counters, API
-- keys, session metadata) so that the database-per-service rule holds for
-- every one of the eight services. No tables are required yet.
CREATE DATABASE gateway_db;
\connect gateway_db

CREATE TABLE api_clients (
    id         UUID PRIMARY KEY,
    name       TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Return to the maintenance database for a clean psql exit.
\connect postgres
