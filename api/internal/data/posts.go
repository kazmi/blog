package data

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrDuplicateSlug = errors.New("duplicate slug")
	ErrEditConflict  = errors.New("edit conflict")
	nonSlugRX        = regexp.MustCompile(`[^\p{L}\p{N}]+`)
)

type Post struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	Body        string     `json:"body,omitempty"`
	Tags        []string   `json:"tags"`
	PublishedAt *time.Time `json:"published_at"`
	DeletedAt   *time.Time `json:"-"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type PostModel struct {
	db *pgxpool.Pool
}

func (m PostModel) Insert(ctx context.Context, p *Post) error {
	if p.Tags == nil {
		p.Tags = []string{}
	}

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	query := `
		INSERT INTO posts (user_id, title, slug, body, tags, published_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at`

	args := []any{p.UserID, p.Title, p.Slug, p.Body, p.Tags, p.PublishedAt}

	err := m.db.QueryRow(ctx, query, args...).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			return ErrDuplicateSlug
		}
		return err
	}

	return nil
}

func (m PostModel) GetBySlug(ctx context.Context, slug string) (*Post, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	query := `
		SELECT id, user_id, title, slug, body, tags, published_at, created_at, updated_at
		FROM posts
		WHERE slug = $1 AND published_at IS NOT NULL AND deleted_at IS NULL`

	var p Post

	err := m.db.QueryRow(ctx, query, slug).Scan(
		&p.ID, &p.UserID, &p.Title, &p.Slug, &p.Body, &p.Tags,
		&p.PublishedAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &p, nil
}

func (m PostModel) GetByID(ctx context.Context, id uuid.UUID) (*Post, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	query := `
		SELECT id, user_id, title, slug, body, tags, published_at, created_at, updated_at
		FROM posts
		WHERE id = $1 AND deleted_at IS NULL`

	var p Post

	err := m.db.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.UserID, &p.Title, &p.Slug, &p.Body, &p.Tags,
		&p.PublishedAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &p, nil
}

type PostFilter struct {
	Deleted bool
}

func (m PostModel) GetAll(ctx context.Context, filter PostFilter, page Pagination) ([]*Post, int, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var total int
	err := m.db.QueryRow(ctx,
		`SELECT count(*) FROM posts WHERE (deleted_at IS NOT NULL) = $1`,
		filter.Deleted,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT id, user_id, title, slug, tags, published_at, created_at, updated_at
		FROM posts
		WHERE (deleted_at IS NOT NULL) = $1
		ORDER BY updated_at DESC, id DESC
		LIMIT $2 OFFSET $3`

	rows, err := m.db.Query(ctx, query, filter.Deleted, page.limit(), page.offset())
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	posts := []*Post{}

	for rows.Next() {
		var p Post

		err := rows.Scan(
			&p.ID,
			&p.UserID,
			&p.Title,
			&p.Slug,
			&p.Tags,
			&p.PublishedAt,
			&p.CreatedAt,
			&p.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		posts = append(posts, &p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return posts, total, nil
}

func (m PostModel) Update(ctx context.Context, p *Post) error {
	if p.Tags == nil {
		p.Tags = []string{}
	}

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	query := `
		UPDATE posts
		SET title = $1, slug = $2, body = $3, tags = $4, published_at = $5, updated_at = now()
		WHERE id = $6 AND deleted_at IS NULL AND updated_at = $7
		RETURNING updated_at`

	args := []any{
		p.Title, p.Slug, p.Body, p.Tags, p.PublishedAt, p.ID, p.UpdatedAt,
	}

	err := m.db.QueryRow(ctx, query, args...).Scan(&p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrEditConflict
		}
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			return ErrDuplicateSlug
		}
		return err
	}
	return nil
}

func (m PostModel) Trash(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	query := `UPDATE posts SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL`

	tag, err := m.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRecordNotFound
	}

	return nil
}

func (m PostModel) Restore(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	query := `UPDATE posts SET deleted_at = NULL WHERE id = $1 AND deleted_at IS NOT NULL`

	tag, err := m.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRecordNotFound
	}

	return nil
}

func (m PostModel) Purge(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	query := `DELETE FROM posts WHERE id = $1 AND deleted_at IS NOT NULL`

	tag, err := m.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRecordNotFound
	}

	return nil
}

// NormalizeTags trims and lowercases tags so "Go " and "go" count as the same tag.
func NormalizeTags(tags []string) []string {
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		out = append(out, strings.ToLower(strings.TrimSpace(t)))
	}
	return out
}

func Slugify(title string) string {
	s := strings.ToLower(title)
	s = nonSlugRX.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")

	if s == "" {
		return "post"
	}
	return s
}
