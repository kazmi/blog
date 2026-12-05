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
		{"nil tags", nil},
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

func TestPostModelGetByID(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name        string
		publishedAt *time.Time
	}{
		{"published", &now},
		{"draft", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			posts, author := setupPosts(t)

			p := newTestPost(author.ID, "hello")
			p.PublishedAt = tt.publishedAt
			if err := posts.Insert(t.Context(), p); err != nil {
				t.Fatalf("Insert: %v", err)
			}

			got, err := posts.GetByID(t.Context(), p.ID)
			if err != nil {
				t.Fatalf("GetByID: %v", err)
			}
			if got.ID != p.ID {
				t.Errorf("ID = %s, want %s", got.ID, p.ID)
			}
			if (got.PublishedAt == nil) != (tt.publishedAt == nil) {
				t.Errorf("PublishedAt = %v, want %v", got.PublishedAt, tt.publishedAt)
			}
		})
	}

	t.Run("missing", func(t *testing.T) {
		posts, _ := setupPosts(t)

		_, err := posts.GetByID(t.Context(), uuid.New())
		if !errors.Is(err, ErrRecordNotFound) {
			t.Errorf("err = %v, want ErrRecordNotFound", err)
		}
	})
}

func TestPostModelGetAll(t *testing.T) {
	posts, author := setupPosts(t)

	got, total, err := posts.GetAll(t.Context(), PostFilter{}, Pagination{Page: 1, PageSize: 2})
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if got == nil || len(got) != 0 || total != 0 {
		t.Errorf("empty table: got %#v and total %d, want an empty, non-nil slice and 0", got, total)
	}

	for _, slug := range []string{"one", "two", "draft", "three", "trashed"} {
		p := newTestPost(author.ID, slug)
		if slug == "draft" {
			p.PublishedAt = nil
		}
		if err := posts.Insert(t.Context(), p); err != nil {
			t.Fatalf("Insert %s: %v", slug, err)
		}
		if slug == "trashed" {
			if err := posts.Trash(t.Context(), p.ID); err != nil {
				t.Fatalf("Trash: %v", err)
			}
		}
	}

	tests := []struct {
		page      int
		want      []string
		wantTotal int
	}{
		{1, []string{"three", "draft"}, 4},
		{2, []string{"two", "one"}, 4},
		{3, nil, 4},
	}
	for _, tt := range tests {
		got, total, err := posts.GetAll(t.Context(), PostFilter{}, Pagination{Page: tt.page, PageSize: 2})
		if err != nil {
			t.Fatalf("page %d: %v", tt.page, err)
		}

		var slugs []string
		for _, p := range got {
			slugs = append(slugs, p.Slug)
			if p.Body != "" {
				t.Errorf("page %d, %s: Body = %q, want it left out", tt.page, p.Slug, p.Body)
			}
		}
		if !slices.Equal(slugs, tt.want) {
			t.Errorf("page %d: slugs = %v, want %v", tt.page, slugs, tt.want)
		}
		if total != tt.wantTotal {
			t.Errorf("page %d: total = %d, want %d", tt.page, total, tt.wantTotal)
		}
	}

	t.Run("trash", func(t *testing.T) {
		got, total, err := posts.GetAll(t.Context(), PostFilter{Deleted: true}, Pagination{Page: 1, PageSize: 10})
		if err != nil {
			t.Fatalf("GetAll: %v", err)
		}
		if total != 1 || len(got) != 1 || got[0].Slug != "trashed" {
			t.Errorf("got %d posts and total %d, want only %q and total 1", len(got), total, "trashed")
		}
	})
}

func TestPostModelUpdate(t *testing.T) {
	posts, author := setupPosts(t)

	p := newTestPost(author.ID, "hello")
	other := newTestPost(author.ID, "taken")
	for _, post := range []*Post{p, other} {
		if err := posts.Insert(t.Context(), post); err != nil {
			t.Fatalf("Insert %s: %v", post.Slug, err)
		}
	}

	t.Run("changes the fields", func(t *testing.T) {
		p.Title = "Hello again"
		p.Tags = []string{"updated"}
		before := p.UpdatedAt

		if err := posts.Update(t.Context(), p); err != nil {
			t.Fatalf("Update: %v", err)
		}
		if !p.UpdatedAt.After(before) {
			t.Errorf("UpdatedAt = %v, want after %v", p.UpdatedAt, before)
		}

		got, err := posts.GetByID(t.Context(), p.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.Title != "Hello again" || !slices.Equal(got.Tags, []string{"updated"}) {
			t.Errorf("got title %q and tags %v", got.Title, got.Tags)
		}
	})

	t.Run("nil tags", func(t *testing.T) {
		clear := *p
		clear.Tags = nil

		if err := posts.Update(t.Context(), &clear); err != nil {
			t.Fatalf("Update: %v", err)
		}
		if clear.Tags == nil || len(clear.Tags) != 0 {
			t.Errorf("Tags = %#v, want an empty, non-nil slice", clear.Tags)
		}
	})

	t.Run("duplicate slug", func(t *testing.T) {
		// Re-read: "nil tags" updated the row through a copy, so p.UpdatedAt is stale.
		fresh, err := posts.GetByID(t.Context(), p.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		fresh.Slug = "taken"

		if err := posts.Update(t.Context(), fresh); !errors.Is(err, ErrDuplicateSlug) {
			t.Errorf("err = %v, want ErrDuplicateSlug", err)
		}
	})

	t.Run("stale copy", func(t *testing.T) {
		stale, err := posts.GetByID(t.Context(), p.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		winner := *stale
		winner.Body = "saved first"
		if err := posts.Update(t.Context(), &winner); err != nil {
			t.Fatalf("first Update: %v", err)
		}

		stale.Tags = []string{"late"}
		if err := posts.Update(t.Context(), stale); !errors.Is(err, ErrEditConflict) {
			t.Errorf("err = %v, want ErrEditConflict", err)
		}

		got, err := posts.GetByID(t.Context(), p.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.Body != "saved first" {
			t.Errorf("body = %q, want the first save kept", got.Body)
		}
	})

	t.Run("missing", func(t *testing.T) {
		missing := newTestPost(author.ID, "missing")
		missing.ID = uuid.New()

		if err := posts.Update(t.Context(), missing); !errors.Is(err, ErrEditConflict) {
			t.Errorf("err = %v, want ErrEditConflict", err)
		}
	})
}

func TestPostModelTrashRestorePurge(t *testing.T) {
	posts, author := setupPosts(t)

	p := newTestPost(author.ID, "hello")
	if err := posts.Insert(t.Context(), p); err != nil {
		t.Fatalf("Insert: %v", err)
	}

	steps := []struct {
		name string
		do   func() error
		want error
	}{
		{"purge a live post", func() error { return posts.Purge(t.Context(), p.ID) }, ErrRecordNotFound},
		{"restore a live post", func() error { return posts.Restore(t.Context(), p.ID) }, ErrRecordNotFound},
		{"trash", func() error { return posts.Trash(t.Context(), p.ID) }, nil},
		{"update a trashed post", func() error { return posts.Update(t.Context(), p) }, ErrEditConflict},
		{"hidden from GetByID", func() error { _, err := posts.GetByID(t.Context(), p.ID); return err }, ErrRecordNotFound},
		{"hidden from GetBySlug", func() error { _, err := posts.GetBySlug(t.Context(), "hello"); return err }, ErrRecordNotFound},
		{"trash again", func() error { return posts.Trash(t.Context(), p.ID) }, ErrRecordNotFound},
		{"restore", func() error { return posts.Restore(t.Context(), p.ID) }, nil},
		{"visible again", func() error { _, err := posts.GetBySlug(t.Context(), "hello"); return err }, nil},
		{"trash before purge", func() error { return posts.Trash(t.Context(), p.ID) }, nil},
		{"purge", func() error { return posts.Purge(t.Context(), p.ID) }, nil},
		{"restore after purge", func() error { return posts.Restore(t.Context(), p.ID) }, ErrRecordNotFound},
	}
	for _, s := range steps {
		if err := s.do(); !errors.Is(err, s.want) {
			t.Fatalf("%s: err = %v, want %v", s.name, err, s.want)
		}
	}
}

func TestNormalizeTags(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{"nil becomes empty", nil, []string{}},
		{"empty stays empty", []string{}, []string{}},
		{"trims spaces", []string{" go ", "\tsql\n"}, []string{"go", "sql"}},
		{"lowercases", []string{"Go", "POSTGRES"}, []string{"go", "postgres"}},
		{"keeps order", []string{"b", "a"}, []string{"b", "a"}},
		{"blank becomes empty string", []string{"   "}, []string{""}},
		{"keeps duplicates for the validator", []string{"Go", " go"}, []string{"go", "go"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NormalizeTags(tt.in)

			if got == nil {
				t.Fatal("got nil, want a non-nil slice")
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSlugify(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"Hello, World!", "hello-world"},
		{"Go 1.27 Released", "go-1-27-released"},
		{"  --Trim me--  ", "trim-me"},
		{"Multiple   spaces", "multiple-spaces"},
		{"already-a-slug", "already-a-slug"},
		{"你好", "你好"},
		{"Привет, мир", "привет-мир"},
		{"Café Crème", "café-crème"},
		{"🚀🚀", "post"},
		{"", "post"},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := Slugify(tt.in); got != tt.want {
				t.Errorf("Slugify(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
