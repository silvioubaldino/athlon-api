-- Remove seed data in reverse dependency order
DELETE FROM media_events   WHERE media_id   LIKE '66666666-0000-0000-0000-%';
DELETE FROM media_athletes WHERE media_id   LIKE '66666666-0000-0000-0000-%';
DELETE FROM media_projects WHERE media_id   LIKE '66666666-0000-0000-0000-%';
DELETE FROM media          WHERE id         LIKE '66666666-0000-0000-0000-%';
DELETE FROM events         WHERE id         LIKE '55555555-0000-0000-0000-%';
DELETE FROM athletes       WHERE id         LIKE '44444444-0000-0000-0000-%';
DELETE FROM project_sports WHERE project_id LIKE '22222222-0000-0000-0000-%';
DELETE FROM sports         WHERE id         LIKE '33333333-0000-0000-0000-%';
DELETE FROM projects       WHERE id         LIKE '22222222-0000-0000-0000-%';
DELETE FROM funding_sources WHERE id        LIKE '11111111-0000-0000-0000-%';
