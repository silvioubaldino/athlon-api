-- Seed data for development only.
-- This migration is controlled at the application level:
-- RunMigrations only applies this when ENV=development.

-- Funding sources
INSERT INTO funding_sources (id, name, type) VALUES
    ('11111111-0000-0000-0000-000000000001', 'Municipal', 'municipal'),
    ('11111111-0000-0000-0000-000000000002', 'Estadual', 'state'),
    ('11111111-0000-0000-0000-000000000003', 'Federal', 'federal'),
    ('11111111-0000-0000-0000-000000000004', 'Privado', 'sponsorship')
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
