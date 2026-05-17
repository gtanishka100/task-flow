package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/taskflow/backend/internal/model"
)

type Store struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *Store {
	return &Store{db: db}
}

// Users

func (s *Store) CreateUser(ctx context.Context, id, name, email, hashedPassword string) (*model.User, error) {
	const q = `
		INSERT INTO users (id, name, email, password)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, email, password, created_at`
	var u model.User
	if err := s.db.GetContext(ctx, &u, q, id, name, email, hashedPassword); err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	const q = `SELECT id, name, email, password, created_at FROM users WHERE email = $1`
	var u model.User
	// User found -> return user
	if err := s.db.GetContext(ctx, &u, q, email); err != nil {
		//Query executed fine, but nothing matched
		if err == sql.ErrNoRows {
			// No user found
			return nil, nil
		}
		// return db error
		return nil, err
	}
	return &u, nil
}

func (s *Store) GetUserByID(ctx context.Context, id string) (*model.User, error) {
	const q = `SELECT id, name, email, password, created_at FROM users WHERE id = $1`
	var u model.User
	if err := s.db.GetContext(ctx, &u, q, id); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (s *Store) ListUsers(ctx context.Context) ([]model.User, error) {
	const q = `SELECT id, name, email, password, created_at FROM users ORDER BY name`
	var users []model.User
	if err := s.db.SelectContext(ctx, &users, q); err != nil {
		return nil, err
	}
	return users, nil
}

// Projects

func (s *Store) CreateProject(ctx context.Context, id, name string, description *string, ownerID string) (*model.Project, error) {
	const q = `
		INSERT INTO projects (id, name, description, owner_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, description, owner_id, created_at`
	var p model.Project
	if err := s.db.GetContext(ctx, &p, q, id, name, description, ownerID); err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) GetProjectByID(ctx context.Context, id string) (*model.Project, error) {
	const q = `SELECT id, name, description, owner_id, created_at FROM projects WHERE id = $1`
	var p model.Project
	if err := s.db.GetContext(ctx, &p, q, id); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

// returns projects the user owns or has tasks assigned to them in.
func (s *Store) ListProjectsForUser(ctx context.Context, userID string) ([]model.Project, error) {
	const q = `
		SELECT DISTINCT p.id, p.name, p.description, p.owner_id, p.created_at
		FROM projects p
		LEFT JOIN tasks t ON t.project_id = p.id
		WHERE p.owner_id = $1 OR t.assignee_id = $1
		ORDER BY p.created_at DESC`
	var projects []model.Project
	if err := s.db.SelectContext(ctx, &projects, q, userID); err != nil {
		return nil, err
	}
	return projects, nil
}

func (s *Store) UpdateProject(ctx context.Context, id string, name *string, description *string) (*model.Project, error) {
	//  dynamic update — only update provided fields.
	fields := map[string]*string{"name": name, "description": description}
	args := []interface{}{}
	set := []string{}
	i := 1
	for col, val := range fields {
		if val != nil {
			set = append(set, fmt.Sprintf("%s = $%d", col, i))
			args = append(args, *val)
			i++
		}
	}
	if len(set) == 0 {
		return s.GetProjectByID(ctx, id)
	}
	args = append(args, id)
	q := fmt.Sprintf(`UPDATE projects SET %s WHERE id = $%d RETURNING id, name, description, owner_id, created_at`,
		joinStrings(set, ", "), i)
	var p model.Project
	if err := s.db.GetContext(ctx, &p, q, args...); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (s *Store) DeleteProject(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM projects WHERE id = $1`, id)
	return err
}

// ---- Tasks ----

func (s *Store) CreateTask(ctx context.Context, id, title string, description *string, status, priority, projectID string, assigneeID *string, dueDate *string, createdBy string) (*model.Task, error) {
	const q = `
		INSERT INTO tasks (id, title, description, status, priority, project_id, assignee_id, due_date, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, title, description, status, priority, project_id, assignee_id, created_by,
		          to_char(due_date, 'YYYY-MM-DD') as due_date, created_at, updated_at`
	var t model.Task
	if err := s.db.GetContext(ctx, &t, q, id, title, description, status, priority, projectID, assigneeID, dueDate, createdBy); err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *Store) GetTaskByID(ctx context.Context, id string) (*model.Task, error) {
	const q = `
		SELECT id, title, description, status, priority, project_id, assignee_id, created_by,
		       to_char(due_date, 'YYYY-MM-DD') as due_date, created_at, updated_at
		FROM tasks WHERE id = $1`
	var t model.Task
	if err := s.db.GetContext(ctx, &t, q, id); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

type TaskFilter struct {
	Status     *string
	AssigneeID *string
}
// Fetch all tasks in a project, with optional filters
func (s *Store) ListTasksByProject(ctx context.Context, projectID string, filter TaskFilter) ([]model.Task, error) {
	q := `
		SELECT id, title, description, status, priority, project_id, assignee_id, created_by,
		       to_char(due_date, 'YYYY-MM-DD') as due_date, created_at, updated_at
		FROM tasks WHERE project_id = $1`
	args := []interface{}{projectID}
	i := 2
	if filter.Status != nil {
		q += fmt.Sprintf(" AND status = $%d", i)
		args = append(args, *filter.Status)
		i++
	}
	if filter.AssigneeID != nil {
		q += fmt.Sprintf(" AND assignee_id = $%d", i)
		args = append(args, *filter.AssigneeID)
		i++
	}
	q += " ORDER BY created_at DESC"
	var tasks []model.Task
	if err := s.db.SelectContext(ctx, &tasks, q, args...); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (s *Store) UpdateTask(ctx context.Context, id string, updates map[string]interface{}) (*model.Task, error) {
	if len(updates) == 0 {
		return s.GetTaskByID(ctx, id)
	}
	set := []string{}
	args := []interface{}{}
	i := 1
	for col, val := range updates {
		set = append(set, fmt.Sprintf("%s = $%d", col, i))
		args = append(args, val)
		i++
	}
	// Always bump updated_at.
	set = append(set, "updated_at = NOW()")
	args = append(args, id)
	q := fmt.Sprintf(`
		UPDATE tasks SET %s WHERE id = $%d
		RETURNING id, title, description, status, priority, project_id, assignee_id, created_by,
		          to_char(due_date, 'YYYY-MM-DD') as due_date, created_at, updated_at`,
		joinStrings(set, ", "), i)
	var t model.Task
	if err := s.db.GetContext(ctx, &t, q, args...); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (s *Store) DeleteTask(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM tasks WHERE id = $1`, id)
	return err
}

func (s *Store) GetProjectStats(ctx context.Context, projectID string) (*model.ProjectStats, error) {
	const statusQ = `
		SELECT status, COUNT(*) as count
		FROM tasks WHERE project_id = $1
		GROUP BY status`
	var byStatus []model.StatusCount
	if err := s.db.SelectContext(ctx, &byStatus, statusQ, projectID); err != nil {
		return nil, err
	}

	const assigneeQ = `
		SELECT t.assignee_id, u.name, COUNT(*) as count
		FROM tasks t
		LEFT JOIN users u ON u.id = t.assignee_id
		WHERE t.project_id = $1
		GROUP BY t.assignee_id, u.name`
	var byAssignee []model.AssigneeCount
	if err := s.db.SelectContext(ctx, &byAssignee, assigneeQ, projectID); err != nil {
		return nil, err
	}

	return &model.ProjectStats{
		ByStatus:   byStatus,
		ByAssignee: byAssignee,
	}, nil
}

func joinStrings(strs []string, sep string) string {
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}
