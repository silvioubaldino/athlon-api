-- 1. funding_sources
CREATE TABLE funding_sources (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(100) NOT NULL,
    type       VARCHAR(20)  NOT NULL CHECK (type IN ('municipal','state','federal','sponsorship')),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (name)
);

-- 2. projects
CREATE TABLE projects (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name              VARCHAR(200) NOT NULL,
    description       TEXT,
    funding_source_id UUID NOT NULL REFERENCES funding_sources(id),
    active            BOOLEAN NOT NULL DEFAULT TRUE,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 3. sports
CREATE TABLE sports (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(100) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 4. project_sports (N:N)
CREATE TABLE project_sports (
    project_id UUID NOT NULL REFERENCES projects(id)  ON DELETE CASCADE,
    sport_id   UUID NOT NULL REFERENCES sports(id)    ON DELETE CASCADE,
    PRIMARY KEY (project_id, sport_id)
);

-- 5. athletes
CREATE TABLE athletes (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name             VARCHAR(200) NOT NULL,
    primary_sport_id UUID REFERENCES sports(id),
    active           BOOLEAN NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 6. events
CREATE TABLE events (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(200) NOT NULL,
    description TEXT,
    start_date  DATE,
    end_date    DATE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 7. media
CREATE TABLE media (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    drive_url      TEXT NOT NULL,
    drive_url_hash CHAR(64) NOT NULL UNIQUE,
    title          VARCHAR(300),
    caption        TEXT,
    media_date     DATE,
    author         VARCHAR(200),
    classified     BOOLEAN NOT NULL DEFAULT FALSE,
    created_by     VARCHAR(200),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 8. Associative tables for media
CREATE TABLE media_projects (
    media_id   UUID NOT NULL REFERENCES media(id)    ON DELETE CASCADE,
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    PRIMARY KEY (media_id, project_id)
);

CREATE TABLE media_sports (
    media_id UUID NOT NULL REFERENCES media(id)  ON DELETE CASCADE,
    sport_id UUID NOT NULL REFERENCES sports(id) ON DELETE CASCADE,
    PRIMARY KEY (media_id, sport_id)
);

CREATE TABLE media_athletes (
    media_id   UUID NOT NULL REFERENCES media(id)    ON DELETE CASCADE,
    athlete_id UUID NOT NULL REFERENCES athletes(id) ON DELETE CASCADE,
    PRIMARY KEY (media_id, athlete_id)
);

CREATE TABLE media_events (
    media_id UUID NOT NULL REFERENCES media(id)  ON DELETE CASCADE,
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    PRIMARY KEY (media_id, event_id)
);
