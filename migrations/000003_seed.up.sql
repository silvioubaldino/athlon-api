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

-- Sports
INSERT INTO sports (id, name) VALUES
    ('33333333-0000-0000-0000-000000000001', 'Atletismo'),
    ('33333333-0000-0000-0000-000000000002', 'Natação'),
    ('33333333-0000-0000-0000-000000000003', 'Judo'),
    ('33333333-0000-0000-0000-000000000004', 'Goalball'),
    ('33333333-0000-0000-0000-000000000005', 'Karate')
ON CONFLICT DO NOTHING;
