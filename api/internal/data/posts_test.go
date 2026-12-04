package data

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kazmi/blog/api/internal/testdb"
)

func setupPosts(t *testing.T) (PostModel, *User) {
	t.Helper()

	models := NewModels(testdb.New(t))

	author := newTestUser("author@example.com")
	if err := models.Users.Insert(t.Context(), author); err != nil {
		t.Fatalf("Insert user: %v", err)
	}

	return models.Posts, author
}

func newTestPost(authorID uuid.UUID, slug string) *Post {
	now := time.Now()

	return &Post{
		UserID:      authorID,
		Title:       "Hello",
		Slug:        slug,
		Body:        "First post",
		Tags:        []string{"go", "sql"},
		PublishedAt: &now,
	}
}

func TestPostModelInsertAndGetBySlug(t *testing.T) {
	tests := []struct {
		name string
		tags []string
	}{
		{"with tags", []string{"go", "sql"}},
		{"without tags", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			posts, author := setupPosts(t)

			p := newTestPost(author.ID, "hello")
			p.Tags = tt.tags
			if err := posts.Insert(t.Context(), p); err != nil {
				t.Fatalf("Insert: %v", err)
			}
			if p.ID == uuid.Nil || p.CreatedAt.IsZero() || p.UpdatedAt.IsZero() {
				t.Errorf("ID and timestamps were not filled in: %+v", p)
			}

			got, err := posts.GetBySlug(t.Context(), "hello")
			if err != nil {
				t.Fatalf("GetBySlug: %v", err)
			}
			if got.ID != p.ID || got.UserID != author.ID {
				t.Errorf("ID, UserID = %s, %s, want %s, %s", got.ID, got.UserID, p.ID, author.ID)
			}
			if got.Title != "Hello" || got.Body != "First post" {
				t.Errorf("Title, Body = %q, %q", got.Title, got.Body)
			}
			if got.Tags == nil || !slices.Equal(got.Tags, tt.tags) {
				t.Errorf("Tags = %#v, want %#v", got.Tags, tt.tags)
			}
			if got.PublishedAt == nil {
				t.Error("PublishedAt is nil, want a time")
			}
		})
	}
}

func TestPostModelInsertDuplicateSlug(t *testing.T) {
	posts, author := setupPosts(t)

	if err := posts.Insert(t.Context(), newTestPost(author.ID, "hello")); err != nil {
		t.Fatalf("first Insert: %v", err)
	}

	err := posts.Insert(t.Context(), newTestPost(author.ID, "hello"))
	if !errors.Is(err, ErrDuplicateSlug) {
		t.Errorf("err = %v, want ErrDuplicateSlug", err)
	}
}

func TestPostModelGetBySlugNotFound(t *testing.T) {
	tests := []struct {
		name string
		slug string
		make func(p *Post)
	}{
		{"missing", "missing", nil},
		{"draft", "draft", func(p *Post) { p.PublishedAt = nil }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			posts, author := setupPosts(t)

			if tt.make != nil {
				p := newTestPost(author.ID, tt.slug)
				tt.make(p)
				if err := posts.Insert(t.Context(), p); err != nil {
					t.Fatalf("Insert: %v", err)
				}
			}

			_, err := posts.GetBySlug(t.Context(), tt.slug)
			if !errors.Is(err, ErrRecordNotFound) {
				t.Errorf("err = %v, want ErrRecordNotFound", err)
			}
		})
	}
}
