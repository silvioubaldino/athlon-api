-- Seed data for development only.
-- This migration is controlled at the application level:
-- RunMigrations only applies this when ENV=development.

-- Funding sources
INSERT INTO funding_sources (id, name, type) VALUES
    ('11111111-0000-0000-0000-000000000001', 'Municipal', 'municipal'),
    ('11111111-0000-0000-0000-000000000002', 'Estadual', 'estadual'),
    ('11111111-0000-0000-0000-000000000003', 'Federal', 'federal'),
    ('11111111-0000-0000-0000-000000000004', 'Privado', 'privado')
ON CONFLICT DO NOTHING;

-- Projects
INSERT INTO projects (id, name, description, funding_source_id, active) VALUES
    ('22222222-0000-0000-0000-000000000001', 'Projeto inicial municipal', 'Projeto inicial municipal', '11111111-0000-0000-0000-000000000001', true),
    ('22222222-0000-0000-0000-000000000002', 'Projeto inicial estadual', 'Projeto inicial estadual', '11111111-0000-0000-0000-000000000002', true),
    ('22222222-0000-0000-0000-000000000003', 'Projeto inicial federal', 'Projeto inicial federal', '11111111-0000-0000-0000-000000000003', true),
    ('22222222-0000-0000-0000-000000000004', 'Projeto inicial privado', 'Projeto inicial privado', '11111111-0000-0000-0000-000000000004', true)
ON CONFLICT DO NOTHING;

-- Sports
INSERT INTO sports (id, name) VALUES
    ('33333333-0000-0000-0000-000000000001', 'Atletismo'),
    ('33333333-0000-0000-0000-000000000002', 'Natação'),
    ('33333333-0000-0000-0000-000000000003', 'Judo'),
    ('33333333-0000-0000-0000-000000000004', 'Goalball'),
    ('33333333-0000-0000-0000-000000000005', 'Karate')
ON CONFLICT DO NOTHING;

-- Project-sport associations
INSERT INTO project_sports (project_id, sport_id) VALUES
    ('22222222-0000-0000-0000-000000000001', '33333333-0000-0000-0000-000000000001'),
    ('22222222-0000-0000-0000-000000000002', '33333333-0000-0000-0000-000000000002'),
    ('22222222-0000-0000-0000-000000000003', '33333333-0000-0000-0000-000000000003')
ON CONFLICT DO NOTHING;

-- Athletes
INSERT INTO athletes (id, name, primary_sport_id, active) VALUES
    ('44444444-0000-0000-0000-000000000001', 'Ana Silva', '33333333-0000-0000-0000-000000000001', true),
    ('44444444-0000-0000-0000-000000000002', 'Carlos Mendes', '33333333-0000-0000-0000-000000000002', true),
    ('44444444-0000-0000-0000-000000000003', 'Beatriz Souza', '33333333-0000-0000-0000-000000000003', true)
ON CONFLICT DO NOTHING;

-- Events
INSERT INTO events (id, name, description, start_date, end_date) VALUES
    ('55555555-0000-0000-0000-000000000001', 'Campeonato estadual de atletismo', 'Campeonato estadual de atletismo', '2025-03-01', '2025-03-03'),
    ('55555555-0000-0000-0000-000000000002', 'Campeonato estadual de natação', 'Campeonato estadual de natação', '2025-04-15', '2025-04-16')
ON CONFLICT DO NOTHING;

-- Media
INSERT INTO media (id, drive_url, drive_url_hash, title, caption, media_date, author, classified, created_by) VALUES
    ('66666666-0000-0000-0000-000000000001', 'https://drive.google.com/file/d/seed001/view', 'seed_hash_001_padded_to_64_chars_xxxxxxxxxxxxxxxxxxxxxxxxxxxx', 'Swimming Training Session', 'Athletes during morning training', '2025-01-10', 'João Fotógrafo', false, 'seed'),
    ('66666666-0000-0000-0000-000000000002', 'https://drive.google.com/file/d/seed002/view', 'seed_hash_002_padded_to_64_chars_xxxxxxxxxxxxxxxxxxxxxxxxxxxx', 'Track Practice', 'Sprinters at the regional track', '2025-01-15', 'Maria Fotógrafa', false, 'seed'),
    ('66666666-0000-0000-0000-000000000003', 'https://drive.google.com/file/d/seed003/view', 'seed_hash_003_padded_to_64_chars_xxxxxxxxxxxxxxxxxxxxxxxxxxxx', 'Basketball Game Highlights', null, '2025-02-01', null, true, 'seed'),
    ('66666666-0000-0000-0000-000000000004', 'https://drive.google.com/file/d/seed004/view', 'seed_hash_004_padded_to_64_chars_xxxxxxxxxxxxxxxxxxxxxxxxxxxx', 'Award Ceremony', 'Athletes receiving medals', '2025-02-10', 'João Fotógrafo', true, 'seed'),
    ('66666666-0000-0000-0000-000000000005', 'https://drive.google.com/file/d/seed005/view', 'seed_hash_005_padded_to_64_chars_xxxxxxxxxxxxxxxxxxxxxxxxxxxx', null, null, null, null, false, 'seed')
ON CONFLICT DO NOTHING;

-- Media associations
INSERT INTO media_projects (media_id, project_id) VALUES
    ('66666666-0000-0000-0000-000000000001', '22222222-0000-0000-0000-000000000001'),
    ('66666666-0000-0000-0000-000000000002', '22222222-0000-0000-0000-000000000002'),
    ('66666666-0000-0000-0000-000000000003', '22222222-0000-0000-0000-000000000003'),
    ('66666666-0000-0000-0000-000000000004', '22222222-0000-0000-0000-000000000001')
ON CONFLICT DO NOTHING;

INSERT INTO media_athletes (media_id, athlete_id) VALUES
    ('66666666-0000-0000-0000-000000000001', '44444444-0000-0000-0000-000000000001'),
    ('66666666-0000-0000-0000-000000000002', '44444444-0000-0000-0000-000000000002')
ON CONFLICT DO NOTHING;

INSERT INTO media_events (media_id, event_id) VALUES
    ('66666666-0000-0000-0000-000000000001', '55555555-0000-0000-0000-000000000001'),
    ('66666666-0000-0000-0000-000000000002', '55555555-0000-0000-0000-000000000002')
ON CONFLICT DO NOTHING;
