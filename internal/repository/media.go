package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/org/athlon/internal/model"
)

// MediaRepository handles database operations for media.
type MediaRepository struct {
	pool *pgxpool.Pool
}

// NewMediaRepository creates a new MediaRepository.
func NewMediaRepository(pool *pgxpool.Pool) *MediaRepository {
	return &MediaRepository{pool: pool}
}

// GetByHash returns a media item by its drive URL hash (for duplicate detection).
func (r *MediaRepository) GetByHash(ctx context.Context, hash string) (*model.Media, error) {
	var m model.Media
	err := r.pool.QueryRow(ctx,
		`SELECT id, drive_url, title, caption, TO_CHAR(media_date,'YYYY-MM-DD'), author, thumbnail_url, mime_type, classified, created_by, created_at, updated_at
         FROM media WHERE drive_url_hash = $1`, hash).
		Scan(&m.ID, &m.DriveURL, &m.Title, &m.Caption, &m.MediaDate, &m.Author, &m.ThumbnailURL, &m.MimeType, &m.Classified, &m.CreatedBy, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("media: %w", ErrNotFound)
		}
		return nil, fmt.Errorf("get media by hash: %w", err)
	}
	return &m, nil
}

// Create inserts a new media item with all associations in a single transaction.
func (r *MediaRepository) Create(ctx context.Context, req model.MediaCreateRequest, hash, createdBy string) (*model.Media, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var m model.Media
	err = tx.QueryRow(ctx,
		`INSERT INTO media (drive_url, drive_url_hash, title, caption, media_date, author, thumbnail_url, mime_type, classified, created_by)
         VALUES ($1, $2, $3, $4, $5::date, $6, $7, $8, false, $9)
         RETURNING id, drive_url, title, caption, TO_CHAR(media_date,'YYYY-MM-DD'), author, thumbnail_url, mime_type, classified, created_by, created_at, updated_at`,
		req.DriveURL, hash, req.Title, req.Caption, req.MediaDate, req.Author, req.ThumbnailURL, req.MimeType, createdBy).
		Scan(&m.ID, &m.DriveURL, &m.Title, &m.Caption, &m.MediaDate, &m.Author, &m.ThumbnailURL, &m.MimeType, &m.Classified, &m.CreatedBy, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("media already exists: %w", ErrDuplicate)
		}
		return nil, fmt.Errorf("insert media: %w", err)
	}

	// Bulk-insert associations
	if err := bulkInsertAssociations(ctx, tx, m.ID, req.ProjectIDs, req.SportIDs, req.AthleteIDs, req.EventIDs); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	return r.GetByID(ctx, m.ID)
}

// GetByID returns a fully hydrated media item by ID.
func (r *MediaRepository) GetByID(ctx context.Context, id string) (*model.Media, error) {
	var m model.Media
	err := r.pool.QueryRow(ctx,
		`SELECT id, drive_url, title, caption, TO_CHAR(media_date,'YYYY-MM-DD'), author, thumbnail_url, mime_type, classified, created_by, created_at, updated_at
         FROM media WHERE id = $1`, id).
		Scan(&m.ID, &m.DriveURL, &m.Title, &m.Caption, &m.MediaDate, &m.Author, &m.ThumbnailURL, &m.MimeType, &m.Classified, &m.CreatedBy, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("media %s: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("get media: %w", err)
	}

	if err := r.loadAssociations(ctx, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// List returns a paginated list of media items matching the given filters.
func (r *MediaRepository) List(ctx context.Context, params model.MediaListParams) (*model.PaginatedResponse[model.Media], error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 20
	}

	where, args := buildMediaFilters(params)
	orderBy := mediaOrderBy(params.OrderBy)

	countSQL := `SELECT COUNT(m.id) FROM media m` + where
	var total int
	if err := r.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count media: %w", err)
	}

	offset := (params.Page - 1) * params.PageSize
	listSQL := `SELECT m.id, m.drive_url, m.title, m.caption,
                    TO_CHAR(m.media_date,'YYYY-MM-DD'), m.author, m.thumbnail_url, m.mime_type, m.classified, m.created_by, m.created_at, m.updated_at
                FROM media m` + where + ` ORDER BY ` + orderBy +
		fmt.Sprintf(` LIMIT %d OFFSET %d`, params.PageSize, offset)

	rows, err := r.pool.Query(ctx, listSQL, args...)
	if err != nil {
		return nil, fmt.Errorf("list media: %w", err)
	}
	defer rows.Close()

	var items []model.Media
	for rows.Next() {
		var m model.Media
		if err := rows.Scan(&m.ID, &m.DriveURL, &m.Title, &m.Caption, &m.MediaDate, &m.Author, &m.ThumbnailURL, &m.MimeType, &m.Classified, &m.CreatedBy, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan media: %w", err)
		}
		items = append(items, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	pages := total / params.PageSize
	if total%params.PageSize != 0 {
		pages++
	}

	return &model.PaginatedResponse[model.Media]{
		Items:    items,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
		Pages:    pages,
	}, nil
}

// Update updates a media item and optionally replaces its associations.
func (r *MediaRepository) Update(ctx context.Context, id string, req model.MediaUpdateRequest) (*model.Media, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Build dynamic SET clause for scalar fields
	setClauses := []string{"updated_at = NOW()"}
	args := []any{id}
	argIdx := 2

	if req.Title != nil {
		setClauses = append(setClauses, fmt.Sprintf("title = $%d", argIdx))
		args = append(args, req.Title)
		argIdx++
	}
	if req.Caption != nil {
		setClauses = append(setClauses, fmt.Sprintf("caption = $%d", argIdx))
		args = append(args, req.Caption)
		argIdx++
	}
	if req.MediaDate != nil {
		setClauses = append(setClauses, fmt.Sprintf("media_date = $%d::date", argIdx))
		args = append(args, req.MediaDate)
		argIdx++
	}
	if req.Author != nil {
		setClauses = append(setClauses, fmt.Sprintf("author = $%d", argIdx))
		args = append(args, req.Author)
		argIdx++
	}
	if req.ThumbnailURL != nil {
		setClauses = append(setClauses, fmt.Sprintf("thumbnail_url = $%d", argIdx))
		args = append(args, req.ThumbnailURL)
		argIdx++
	}
	if req.MimeType != nil {
		setClauses = append(setClauses, fmt.Sprintf("mime_type = $%d", argIdx))
		args = append(args, req.MimeType)
		argIdx++
	}
	if req.Classified != nil {
		setClauses = append(setClauses, fmt.Sprintf("classified = $%d", argIdx))
		args = append(args, req.Classified)
		argIdx++
	}

	updateSQL := `UPDATE media SET ` + strings.Join(setClauses, ", ") + ` WHERE id = $1`
	if _, err := tx.Exec(ctx, updateSQL, args...); err != nil {
		return nil, fmt.Errorf("update media scalars: %w", err)
	}

	// Replace associations if provided
	if req.ProjectIDs != nil {
		if _, err := tx.Exec(ctx, `DELETE FROM media_projects WHERE media_id = $1`, id); err != nil {
			return nil, fmt.Errorf("delete media_projects: %w", err)
		}
		if err := bulkInsertProjects(ctx, tx, id, *req.ProjectIDs); err != nil {
			return nil, err
		}
	}
	if req.SportIDs != nil {
		if _, err := tx.Exec(ctx, `DELETE FROM media_sports WHERE media_id = $1`, id); err != nil {
			return nil, fmt.Errorf("delete media_sports: %w", err)
		}
		if err := bulkInsertSports(ctx, tx, id, *req.SportIDs); err != nil {
			return nil, err
		}
	}
	if req.AthleteIDs != nil {
		if _, err := tx.Exec(ctx, `DELETE FROM media_athletes WHERE media_id = $1`, id); err != nil {
			return nil, fmt.Errorf("delete media_athletes: %w", err)
		}
		if err := bulkInsertAthletes(ctx, tx, id, *req.AthleteIDs); err != nil {
			return nil, err
		}
	}
	if req.EventIDs != nil {
		if _, err := tx.Exec(ctx, `DELETE FROM media_events WHERE media_id = $1`, id); err != nil {
			return nil, fmt.Errorf("delete media_events: %w", err)
		}
		if err := bulkInsertEvents(ctx, tx, id, *req.EventIDs); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	return r.GetByID(ctx, id)
}

// Delete removes a media item by ID (cascades via DB constraints).
func (r *MediaRepository) Delete(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM media WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete media: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("media %s: %w", id, ErrNotFound)
	}
	return nil
}

// GetNextUnclassified returns the oldest unclassified media item.
func (r *MediaRepository) GetNextUnclassified(ctx context.Context) (*model.Media, error) {
	var id string
	err := r.pool.QueryRow(ctx,
		`SELECT id FROM media WHERE classified = false ORDER BY created_at ASC LIMIT 1`).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("no unclassified media: %w", ErrNotFound)
		}
		return nil, fmt.Errorf("get next unclassified: %w", err)
	}
	return r.GetByID(ctx, id)
}

// GetProjectIDsForMedia returns project IDs associated with a media item.
func (r *MediaRepository) GetProjectIDsForMedia(ctx context.Context, mediaID string) ([]string, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT project_id FROM media_projects WHERE media_id = $1`, mediaID)
	if err != nil {
		return nil, fmt.Errorf("get project IDs for media: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// loadAssociations populates Projects, Sports, Athletes, Events, and FundingSources on a Media item.
func (r *MediaRepository) loadAssociations(ctx context.Context, m *model.Media) error {
	// Projects
	pRows, err := r.pool.Query(ctx,
		`SELECT p.id, p.name, p.description, p.funding_source_id, p.active, p.created_at, p.updated_at
         FROM projects p JOIN media_projects mp ON mp.project_id = p.id WHERE mp.media_id = $1`, m.ID)
	if err != nil {
		return fmt.Errorf("load projects: %w", err)
	}
	defer pRows.Close()
	for pRows.Next() {
		var p model.Project
		if err := pRows.Scan(&p.ID, &p.Name, &p.Description, &p.FundingSourceID, &p.Active, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return err
		}
		m.Projects = append(m.Projects, p)
	}
	pRows.Close()

	// Sports
	sRows, err := r.pool.Query(ctx,
		`SELECT s.id, s.name, s.created_at FROM sports s JOIN media_sports ms ON ms.sport_id = s.id WHERE ms.media_id = $1`, m.ID)
	if err != nil {
		return fmt.Errorf("load sports: %w", err)
	}
	defer sRows.Close()
	for sRows.Next() {
		var s model.Sport
		if err := sRows.Scan(&s.ID, &s.Name, &s.CreatedAt); err != nil {
			return err
		}
		m.Sports = append(m.Sports, s)
	}
	sRows.Close()

	// Athletes
	aRows, err := r.pool.Query(ctx,
		`SELECT a.id, a.name, a.primary_sport_id, a.active, a.created_at, a.updated_at
         FROM athletes a JOIN media_athletes ma ON ma.athlete_id = a.id WHERE ma.media_id = $1`, m.ID)
	if err != nil {
		return fmt.Errorf("load athletes: %w", err)
	}
	defer aRows.Close()
	for aRows.Next() {
		var a model.Athlete
		if err := aRows.Scan(&a.ID, &a.Name, &a.PrimarySportID, &a.Active, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return err
		}
		m.Athletes = append(m.Athletes, a)
	}
	aRows.Close()

	// Events
	eRows, err := r.pool.Query(ctx,
		`SELECT e.id, e.name, e.description, TO_CHAR(e.start_date,'YYYY-MM-DD'), TO_CHAR(e.end_date,'YYYY-MM-DD'), e.created_at, e.updated_at
         FROM events e JOIN media_events me ON me.event_id = e.id WHERE me.media_id = $1`, m.ID)
	if err != nil {
		return fmt.Errorf("load events: %w", err)
	}
	defer eRows.Close()
	for eRows.Next() {
		var e model.Event
		if err := eRows.Scan(&e.ID, &e.Name, &e.Description, &e.StartDate, &e.EndDate, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return err
		}
		m.Events = append(m.Events, e)
	}
	eRows.Close()

	// FundingSources (derived from projects)
	if len(m.Projects) > 0 {
		projectIDs := make([]string, len(m.Projects))
		for i, p := range m.Projects {
			projectIDs[i] = p.ID
		}
		fsRows, err := r.pool.Query(ctx,
			`SELECT DISTINCT fs.id, fs.name, fs.type, fs.created_at, fs.updated_at
             FROM funding_sources fs
             JOIN projects p ON p.funding_source_id = fs.id
             WHERE p.id = ANY($1)`, projectIDs)
		if err != nil {
			return fmt.Errorf("load funding sources: %w", err)
		}
		defer fsRows.Close()
		for fsRows.Next() {
			var fs model.FundingSource
			if err := fsRows.Scan(&fs.ID, &fs.Name, &fs.Type, &fs.CreatedAt, &fs.UpdatedAt); err != nil {
				return err
			}
			m.FundingSources = append(m.FundingSources, fs)
		}
	}

	return nil
}

// buildMediaFilters constructs WHERE clause and args for media list queries.
func buildMediaFilters(params model.MediaListParams) (string, []any) {
	var conditions []string
	var args []any
	idx := 1

	if params.Q != "" {
		conditions = append(conditions, fmt.Sprintf(
			`(m.title ILIKE $%d OR m.caption ILIKE $%d)`, idx, idx))
		args = append(args, "%"+params.Q+"%")
		idx++
	}
	if params.Classified != nil {
		conditions = append(conditions, fmt.Sprintf(`m.classified = $%d`, idx))
		args = append(args, *params.Classified)
		idx++
	}
	if len(params.ProjectIDs) > 0 {
		conditions = append(conditions, fmt.Sprintf(
			`m.id IN (SELECT media_id FROM media_projects WHERE project_id = ANY($%d))`, idx))
		args = append(args, params.ProjectIDs)
		idx++
	}
	if len(params.FundingSourceIDs) > 0 {
		conditions = append(conditions, fmt.Sprintf(
			`m.id IN (SELECT mp.media_id FROM media_projects mp JOIN projects p ON p.id = mp.project_id WHERE p.funding_source_id = ANY($%d))`, idx))
		args = append(args, params.FundingSourceIDs)
		idx++
	}
	if len(params.SportIDs) > 0 {
		conditions = append(conditions, fmt.Sprintf(
			`m.id IN (SELECT media_id FROM media_sports WHERE sport_id = ANY($%d))`, idx))
		args = append(args, params.SportIDs)
		idx++
	}
	if len(params.AthleteIDs) > 0 {
		conditions = append(conditions, fmt.Sprintf(
			`m.id IN (SELECT media_id FROM media_athletes WHERE athlete_id = ANY($%d))`, idx))
		args = append(args, params.AthleteIDs)
		idx++
	}
	if len(params.EventIDs) > 0 {
		conditions = append(conditions, fmt.Sprintf(
			`m.id IN (SELECT media_id FROM media_events WHERE event_id = ANY($%d))`, idx))
		args = append(args, params.EventIDs)
		idx++
	}
	if params.DateFrom != nil {
		conditions = append(conditions, fmt.Sprintf(`m.media_date >= $%d::date`, idx))
		args = append(args, *params.DateFrom)
		idx++
	}
	if params.DateTo != nil {
		conditions = append(conditions, fmt.Sprintf(`m.media_date <= $%d::date`, idx))
		args = append(args, *params.DateTo)
		idx++
	}

	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}
	return where, args
}

func mediaOrderBy(orderBy string) string {
	switch orderBy {
	case "media_date_asc":
		return "m.media_date ASC NULLS LAST"
	case "created_at_desc":
		return "m.created_at DESC"
	default:
		return "m.media_date DESC NULLS LAST"
	}
}

// pgxTx is a minimal interface for transaction operations used in bulk inserts.
type pgxTx interface {
	Exec(ctx context.Context, sql string, arguments ...any) (interface{ RowsAffected() int64 }, error)
}

func bulkInsertAssociations(ctx context.Context, tx pgx.Tx, mediaID string, projectIDs, sportIDs, athleteIDs, eventIDs []string) error {
	if err := bulkInsertProjects(ctx, tx, mediaID, projectIDs); err != nil {
		return err
	}
	if err := bulkInsertSports(ctx, tx, mediaID, sportIDs); err != nil {
		return err
	}
	if err := bulkInsertAthletes(ctx, tx, mediaID, athleteIDs); err != nil {
		return err
	}
	return bulkInsertEvents(ctx, tx, mediaID, eventIDs)
}

func bulkInsertProjects(ctx context.Context, tx pgx.Tx, mediaID string, ids []string) error {
	for _, id := range deduplicate(ids) {
		if _, err := tx.Exec(ctx, `INSERT INTO media_projects (media_id, project_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, mediaID, id); err != nil {
			return fmt.Errorf("insert media_project: %w", err)
		}
	}
	return nil
}

func bulkInsertSports(ctx context.Context, tx pgx.Tx, mediaID string, ids []string) error {
	for _, id := range deduplicate(ids) {
		if _, err := tx.Exec(ctx, `INSERT INTO media_sports (media_id, sport_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, mediaID, id); err != nil {
			return fmt.Errorf("insert media_sport: %w", err)
		}
	}
	return nil
}

func bulkInsertAthletes(ctx context.Context, tx pgx.Tx, mediaID string, ids []string) error {
	for _, id := range deduplicate(ids) {
		if _, err := tx.Exec(ctx, `INSERT INTO media_athletes (media_id, athlete_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, mediaID, id); err != nil {
			return fmt.Errorf("insert media_athlete: %w", err)
		}
	}
	return nil
}

func bulkInsertEvents(ctx context.Context, tx pgx.Tx, mediaID string, ids []string) error {
	for _, id := range deduplicate(ids) {
		if _, err := tx.Exec(ctx, `INSERT INTO media_events (media_id, event_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, mediaID, id); err != nil {
			return fmt.Errorf("insert media_event: %w", err)
		}
	}
	return nil
}

// deduplicate returns a slice with duplicate strings removed.
func deduplicate(ids []string) []string {
	seen := make(map[string]struct{})
	var result []string
	for _, id := range ids {
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			result = append(result, id)
		}
	}
	return result
}
