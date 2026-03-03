package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/org/athlon/internal/model"
)

// ProjectRepository handles database operations for projects.
type ProjectRepository struct {
	pool *pgxpool.Pool
}

// NewProjectRepository creates a new ProjectRepository.
func NewProjectRepository(pool *pgxpool.Pool) *ProjectRepository {
	return &ProjectRepository{pool: pool}
}

// List returns all projects.
func (r *ProjectRepository) List(ctx context.Context) ([]model.Project, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, description, funding_source_id, active, created_at, updated_at
         FROM projects ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}
	defer rows.Close()

	var result []model.Project
	for rows.Next() {
		var p model.Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.FundingSourceID, &p.Active, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan project: %w", err)
		}
		result = append(result, p)
	}
	return result, rows.Err()
}

// GetByID returns a project by ID.
func (r *ProjectRepository) GetByID(ctx context.Context, id string) (*model.Project, error) {
	var p model.Project
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, description, funding_source_id, active, created_at, updated_at
         FROM projects WHERE id = $1`, id).
		Scan(&p.ID, &p.Name, &p.Description, &p.FundingSourceID, &p.Active, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("project %s: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("get project: %w", err)
	}
	return &p, nil
}

// Create inserts a new project.
func (r *ProjectRepository) Create(ctx context.Context, req model.CreateProjectRequest) (*model.Project, error) {
	active := true
	if req.Active != nil {
		active = *req.Active
	}

	var p model.Project
	err := r.pool.QueryRow(ctx,
		`INSERT INTO projects (name, description, funding_source_id, active)
         VALUES ($1, $2, $3, $4)
         RETURNING id, name, description, funding_source_id, active, created_at, updated_at`,
		req.Name, req.Description, req.FundingSourceID, active).
		Scan(&p.ID, &p.Name, &p.Description, &p.FundingSourceID, &p.Active, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if isForeignKeyViolation(err) {
			return nil, fmt.Errorf("funding source not found: %w", ErrNotFound)
		}
		return nil, fmt.Errorf("create project: %w", err)
	}
	return &p, nil
}

// Update partially updates a project.
func (r *ProjectRepository) Update(ctx context.Context, id string, req model.UpdateProjectRequest) (*model.Project, error) {
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Description != nil {
		existing.Description = req.Description
	}
	if req.FundingSourceID != nil {
		existing.FundingSourceID = *req.FundingSourceID
	}
	if req.Active != nil {
		existing.Active = *req.Active
	}

	var p model.Project
	err = r.pool.QueryRow(ctx,
		`UPDATE projects SET name = $2, description = $3, funding_source_id = $4, active = $5, updated_at = NOW()
         WHERE id = $1
         RETURNING id, name, description, funding_source_id, active, created_at, updated_at`,
		id, existing.Name, existing.Description, existing.FundingSourceID, existing.Active).
		Scan(&p.ID, &p.Name, &p.Description, &p.FundingSourceID, &p.Active, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if isForeignKeyViolation(err) {
			return nil, fmt.Errorf("funding source not found: %w", ErrNotFound)
		}
		return nil, fmt.Errorf("update project: %w", err)
	}
	return &p, nil
}

// Delete removes a project by ID.
func (r *ProjectRepository) Delete(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM projects WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete project: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("project %s: %w", id, ErrNotFound)
	}
	return nil
}

// ListSportsByProject returns sports linked to a project.
func (r *ProjectRepository) ListSportsByProject(ctx context.Context, projectID string) ([]model.Sport, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT s.id, s.name, s.created_at
         FROM sports s
         JOIN project_sports ps ON ps.sport_id = s.id
         WHERE ps.project_id = $1
         ORDER BY s.name`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list sports by project: %w", err)
	}
	defer rows.Close()

	var result []model.Sport
	for rows.Next() {
		var s model.Sport
		if err := rows.Scan(&s.ID, &s.Name, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan sport: %w", err)
		}
		result = append(result, s)
	}
	return result, rows.Err()
}

// HasMedia checks if any media references the given project.
func (r *ProjectRepository) HasMedia(ctx context.Context, projectID string) (bool, error) {
	var count int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM media_projects WHERE project_id = $1`, projectID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("check project media: %w", err)
	}
	return count > 0, nil
}

// GetSportIDsForProjects returns all sport IDs linked to the given project IDs.
func (r *ProjectRepository) GetSportIDsForProjects(ctx context.Context, projectIDs []string) ([]string, error) {
	if len(projectIDs) == 0 {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx,
		`SELECT DISTINCT sport_id FROM project_sports WHERE project_id = ANY($1)`,
		projectIDs)
	if err != nil {
		return nil, fmt.Errorf("get sport IDs for projects: %w", err)
	}
	defer rows.Close()

	var result []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	return result, rows.Err()
}
