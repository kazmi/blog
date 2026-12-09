package main

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kazmi/blog/api/internal/data"
)

func TestCreatePost(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")
	token, err := app.accessTokens.Create(user.ID.String())
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	payload := `{"title":"Hello, World!","body":"First post","tags":[" Go ","SQL"],"published":true}`
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/posts", strings.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	app.routes().ServeHTTP(res, req)

	if res.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", res.Code, res.Body.String())
	}

	var body struct {
		ID          string   `json:"id"`
		Slug        string   `json:"slug"`
		Tags        []string `json:"tags"`
		PublishedAt *string  `json:"published_at"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}

	if want := "/v1/admin/posts/" + body.ID; res.Header().Get("Location") != want {
		t.Errorf("Location = %q, want %q", res.Header().Get("Location"), want)
	}
	if body.Slug != "hello-world" {
		t.Errorf("slug = %q, want hello-world", body.Slug)
	}
	if !slices.Equal(body.Tags, []string{"go", "sql"}) {
		t.Errorf("tags = %q, want [go sql]", body.Tags)
	}
	if body.PublishedAt == nil {
		t.Error("published_at is null, want it set")
	}
}

func TestCreatePostErrors(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")
	token, err := app.accessTokens.Create(user.ID.String())
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	taken := &data.Post{UserID: user.ID, Title: "Taken", Slug: "taken", Body: "x"}
	if err := app.models.Posts.Insert(t.Context(), taken); err != nil {
		t.Fatalf("insert post: %v", err)
	}

	tests := []struct {
		name        string
		token       string
		payload     string
		wantStatus  int
		wantPointer string
	}{
		{"no token", "", `{"title":"Hello","body":"x"}`, http.StatusUnauthorized, ""},
		{"malformed JSON", token, `{"title":`, http.StatusBadRequest, ""},
		{"unknown field", token, `{"title":"Hello","body":"x","slug":"custom"}`, http.StatusBadRequest, ""},
		{"duplicate title", token, `{"title":"Taken","body":"x"}`, http.StatusConflict, ""},
		{"missing title", token, `{"body":"x"}`, http.StatusUnprocessableEntity, "#/title"},
		{"missing body", token, `{"title":"Hello"}`, http.StatusUnprocessableEntity, "#/body"},
		{"too many tags", token, `{"title":"Hello","body":"x","tags":["a","b","c","d","e","f","g","h","i","j","k"]}`, http.StatusUnprocessableEntity, "#/tags"},
		{"duplicate tags", token, `{"title":"Hello","body":"x","tags":["Go"," go"]}`, http.StatusUnprocessableEntity, "#/tags"},
		{"comma in a tag", token, `{"title":"Hello","body":"x","tags":["research, notes"]}`, http.StatusUnprocessableEntity, "#/tags"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/v1/admin/posts", strings.NewReader(tt.payload))
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			res := httptest.NewRecorder()
			app.routes().ServeHTTP(res, req)

			if res.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", res.Code, tt.wantStatus, res.Body.String())
			}
			if tt.wantPointer == "" {
				return
			}

			var body struct {
				Errors []validationError `json:"errors"`
			}
			if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if !slices.ContainsFunc(body.Errors, func(e validationError) bool { return e.Pointer == tt.wantPointer }) {
				t.Errorf("errors = %+v, want one with pointer %q", body.Errors, tt.wantPointer)
			}
		})
	}
}

func TestShowPost(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")
	token, err := app.accessTokens.Create(user.ID.String())
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	draft := &data.Post{UserID: user.ID, Title: "Draft", Slug: "draft", Body: "Not yet"}
	if err := app.models.Posts.Insert(t.Context(), draft); err != nil {
		t.Fatalf("insert post: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/admin/posts/"+draft.ID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res := httptest.NewRecorder()
	app.routes().ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", res.Code, res.Body.String())
	}

	var body struct {
		ID   string `json:"id"`
		Body string `json:"body"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.ID != draft.ID.String() || body.Body != "Not yet" {
		t.Errorf("body = %+v, want id %s with its body", body, draft.ID)
	}
}

func TestShowPostErrors(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")
	token, err := app.accessTokens.Create(user.ID.String())
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	trashed := &data.Post{UserID: user.ID, Title: "Trashed", Slug: "trashed", Body: "x"}
	if err := app.models.Posts.Insert(t.Context(), trashed); err != nil {
		t.Fatalf("insert post: %v", err)
	}
	if err := app.models.Posts.Trash(t.Context(), trashed.ID); err != nil {
		t.Fatalf("trash post: %v", err)
	}

	tests := []struct {
		name       string
		token      string
		id         string
		wantStatus int
	}{
		{"no token", "", trashed.ID.String(), http.StatusUnauthorized},
		{"not a UUID", token, "abc", http.StatusNotFound},
		{"unknown ID", token, uuid.NewString(), http.StatusNotFound},
		{"in the trash", token, trashed.ID.String(), http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/v1/admin/posts/"+tt.id, nil)
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			res := httptest.NewRecorder()
			app.routes().ServeHTTP(res, req)

			if res.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", res.Code, tt.wantStatus, res.Body.String())
			}
		})
	}
}

func TestUpdatePost(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")
	token, err := app.accessTokens.Create(user.ID.String())
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	past := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	// publishState is what published_at should be after the request.
	type publishState int

	const (
		draft     publishState = iota + 1 // null
		kept                              // still past
		published                         // set to a new date
	)

	tests := []struct {
		name          string
		title         string
		published     bool
		tags          []string
		payload       string
		wantTitle     string
		wantSlug      string
		wantBody      string
		wantTags      []string
		wantPublished publishState
	}{
		{"title, slug and tags", "Old title", false, nil, `{"title":"New Title","tags":[" Go "]}`,
			"New Title", "new-title", "x", []string{"go"}, draft},
		{"body only keeps the rest", "Keep me", false, []string{"a"}, `{"body":"new body"}`,
			"Keep me", "keep-me", "new body", []string{"a"}, draft},
		{"empty tags remove them", "Clear tags", false, []string{"a"}, `{"tags":[]}`,
			"Clear tags", "clear-tags", "x", []string{}, draft},
		{"publish a draft", "To publish", false, nil, `{"published":true}`,
			"To publish", "to-publish", "x", []string{}, published},
		{"publish again keeps the date", "Already out", true, nil, `{"published":true}`,
			"Already out", "already-out", "x", []string{}, kept},
		{"unpublish", "Pull back", true, nil, `{"published":false}`,
			"Pull back", "pull-back", "x", []string{}, draft},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			post := &data.Post{UserID: user.ID, Title: tt.title, Slug: data.Slugify(tt.title), Body: "x", Tags: tt.tags}
			if tt.published {
				post.PublishedAt = &past
			}
			if err := app.models.Posts.Insert(t.Context(), post); err != nil {
				t.Fatalf("insert post: %v", err)
			}

			req := httptest.NewRequest(http.MethodPatch, "/v1/admin/posts/"+post.ID.String(), strings.NewReader(tt.payload))
			req.Header.Set("Authorization", "Bearer "+token)
			res := httptest.NewRecorder()
			app.routes().ServeHTTP(res, req)

			if res.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", res.Code, res.Body.String())
			}

			var body struct {
				Title       string     `json:"title"`
				Slug        string     `json:"slug"`
				Body        string     `json:"body"`
				Tags        []string   `json:"tags"`
				PublishedAt *time.Time `json:"published_at"`
			}
			if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}

			if body.Title != tt.wantTitle || body.Slug != tt.wantSlug || body.Body != tt.wantBody {
				t.Errorf("title, slug, body = %q, %q, %q, want %q, %q, %q",
					body.Title, body.Slug, body.Body, tt.wantTitle, tt.wantSlug, tt.wantBody)
			}
			if !slices.Equal(body.Tags, tt.wantTags) {
				t.Errorf("tags = %q, want %q", body.Tags, tt.wantTags)
			}

			switch tt.wantPublished {
			case draft:
				if body.PublishedAt != nil {
					t.Errorf("published_at = %v, want null", body.PublishedAt)
				}
			case kept:
				if body.PublishedAt == nil || !body.PublishedAt.Equal(past) {
					t.Errorf("published_at = %v, want %v", body.PublishedAt, past)
				}
			case published:
				if body.PublishedAt == nil || body.PublishedAt.Equal(past) {
					t.Errorf("published_at = %v, want a new date", body.PublishedAt)
				}
			default:
				t.Fatalf("wantPublished not set")
			}
		})
	}
}

func TestUpdatePostErrors(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")
	token, err := app.accessTokens.Create(user.ID.String())
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	insert := func(title string) *data.Post {
		p := &data.Post{UserID: user.ID, Title: title, Slug: data.Slugify(title), Body: "x"}
		if err := app.models.Posts.Insert(t.Context(), p); err != nil {
			t.Fatalf("insert post: %v", err)
		}
		return p
	}

	post := insert("Mine")
	insert("Taken")
	trashed := insert("Trashed")
	if err := app.models.Posts.Trash(t.Context(), trashed.ID); err != nil {
		t.Fatalf("trash post: %v", err)
	}

	id := post.ID.String()

	tests := []struct {
		name        string
		token       string
		id          string
		payload     string
		wantStatus  int
		wantPointer string
	}{
		{"no token", "", id, `{"body":"y"}`, http.StatusUnauthorized, ""},
		{"not a UUID", token, "abc", `{"body":"y"}`, http.StatusNotFound, ""},
		{"unknown ID", token, uuid.NewString(), `{"body":"y"}`, http.StatusNotFound, ""},
		{"in the trash", token, trashed.ID.String(), `{"body":"y"}`, http.StatusNotFound, ""},
		{"malformed JSON", token, id, `{"body":`, http.StatusBadRequest, ""},
		{"unknown field", token, id, `{"slug":"custom"}`, http.StatusBadRequest, ""},
		{"duplicate title", token, id, `{"title":"Taken"}`, http.StatusConflict, ""},
		{"blank title", token, id, `{"title":"  "}`, http.StatusUnprocessableEntity, "#/title"},
		{"blank body", token, id, `{"body":""}`, http.StatusUnprocessableEntity, "#/body"},
		{"duplicate tags", token, id, `{"tags":["Go"," go"]}`, http.StatusUnprocessableEntity, "#/tags"},
		{"comma in a tag", token, id, `{"tags":["research, notes"]}`, http.StatusUnprocessableEntity, "#/tags"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPatch, "/v1/admin/posts/"+tt.id, strings.NewReader(tt.payload))
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			res := httptest.NewRecorder()
			app.routes().ServeHTTP(res, req)

			if res.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", res.Code, tt.wantStatus, res.Body.String())
			}
			if tt.wantPointer == "" {
				return
			}

			var body struct {
				Errors []validationError `json:"errors"`
			}
			if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if !slices.ContainsFunc(body.Errors, func(e validationError) bool { return e.Pointer == tt.wantPointer }) {
				t.Errorf("errors = %+v, want one with pointer %q", body.Errors, tt.wantPointer)
			}
		})
	}
}

func TestListPosts(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")
	token, err := app.accessTokens.Create(user.ID.String())
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	now := time.Now()
	for _, title := range []string{"First", "Draft", "Third", "Trashed"} {
		p := &data.Post{UserID: user.ID, Title: title, Slug: data.Slugify(title), Body: "x"}
		if title != "Draft" {
			p.PublishedAt = &now
		}
		if err := app.models.Posts.Insert(t.Context(), p); err != nil {
			t.Fatalf("insert post: %v", err)
		}
		if title == "Trashed" {
			if err := app.models.Posts.Trash(t.Context(), p.ID); err != nil {
				t.Fatalf("trash post: %v", err)
			}
		}
	}

	tests := []struct {
		name      string
		query     string
		wantSlugs []string
		wantTotal int
	}{
		{"defaults", "", []string{"third", "draft", "first"}, 3},
		{"first page", "?page=1&page_size=2", []string{"third", "draft"}, 3},
		{"second page", "?page=2&page_size=2", []string{"first"}, 3},
		{"past the end", "?page=3&page_size=2", []string{}, 3},
		{"trash", "?deleted=true", []string{"trashed"}, 1},
		{"not the trash", "?deleted=false", []string{"third", "draft", "first"}, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/v1/admin/posts"+tt.query, nil)
			req.Header.Set("Authorization", "Bearer "+token)
			res := httptest.NewRecorder()
			app.routes().ServeHTTP(res, req)

			if res.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", res.Code, res.Body.String())
			}

			// Decode into a map: encoding/json matches struct fields case-insensitively,
			// so a struct would accept "Total" where the spec says "total".
			var raw map[string]json.RawMessage
			if err := json.NewDecoder(res.Body).Decode(&raw); err != nil {
				t.Fatalf("decode body: %v", err)
			}

			var posts []map[string]any
			if err := json.Unmarshal(raw["posts"], &posts); err != nil {
				t.Fatalf("decode posts: %v", err)
			}
			var total int
			if err := json.Unmarshal(raw["total"], &total); err != nil {
				t.Fatalf(`decode "total": %v (keys: %v)`, err, slices.Sorted(maps.Keys(raw)))
			}

			slugs := []string{}
			for _, p := range posts {
				slugs = append(slugs, p["slug"].(string))
				if _, ok := p["body"]; ok {
					t.Errorf("post %v has a body, want summaries only", p["slug"])
				}
			}
			if !slices.Equal(slugs, tt.wantSlugs) {
				t.Errorf("slugs = %q, want %q", slugs, tt.wantSlugs)
			}
			if total != tt.wantTotal {
				t.Errorf("total = %d, want %d", total, tt.wantTotal)
			}
		})
	}
}

func TestListPostsErrors(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")
	token, err := app.accessTokens.Create(user.ID.String())
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	tests := []struct {
		name        string
		token       string
		query       string
		wantStatus  int
		wantPointer string
	}{
		{"no token", "", "", http.StatusUnauthorized, ""},
		{"page not a number", token, "?page=abc", http.StatusUnprocessableEntity, "#/page"},
		{"page zero", token, "?page=0", http.StatusUnprocessableEntity, "#/page"},
		{"page too big", token, "?page=10000001", http.StatusUnprocessableEntity, "#/page"},
		{"page size not a number", token, "?page_size=abc", http.StatusUnprocessableEntity, "#/page_size"},
		{"page size zero", token, "?page_size=0", http.StatusUnprocessableEntity, "#/page_size"},
		{"page size too big", token, "?page_size=101", http.StatusUnprocessableEntity, "#/page_size"},
		{"deleted not a boolean", token, "?deleted=maybe", http.StatusUnprocessableEntity, "#/deleted"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/v1/admin/posts"+tt.query, nil)
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			res := httptest.NewRecorder()
			app.routes().ServeHTTP(res, req)

			if res.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", res.Code, tt.wantStatus, res.Body.String())
			}
			if tt.wantPointer == "" {
				return
			}

			var body struct {
				Errors []validationError `json:"errors"`
			}
			if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if !slices.ContainsFunc(body.Errors, func(e validationError) bool { return e.Pointer == tt.wantPointer }) {
				t.Errorf("errors = %+v, want one with pointer %q", body.Errors, tt.wantPointer)
			}
		})
	}
}

func TestTrashRestorePurgePost(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")
	token, err := app.accessTokens.Create(user.ID.String())
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	post := &data.Post{UserID: user.ID, Title: "Hello", Slug: "hello", Body: "x"}
	if err := app.models.Posts.Insert(t.Context(), post); err != nil {
		t.Fatalf("insert post: %v", err)
	}
	path := "/v1/admin/posts/" + post.ID.String()

	steps := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{"purge a live post", http.MethodDelete, path + "/permanent", http.StatusNotFound},
		{"restore a live post", http.MethodPost, path + "/restore", http.StatusNotFound},
		{"trash", http.MethodDelete, path, http.StatusNoContent},
		{"hidden after trash", http.MethodGet, path, http.StatusNotFound},
		{"trash again", http.MethodDelete, path, http.StatusNotFound},
		{"restore", http.MethodPost, path + "/restore", http.StatusNoContent},
		{"visible after restore", http.MethodGet, path, http.StatusOK},
		{"trash before purge", http.MethodDelete, path, http.StatusNoContent},
		{"purge", http.MethodDelete, path + "/permanent", http.StatusNoContent},
		{"restore after purge", http.MethodPost, path + "/restore", http.StatusNotFound},
	}

	// The steps share one post and run in order, so stop at the first failure.
	for _, s := range steps {
		req := httptest.NewRequest(s.method, s.path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		res := httptest.NewRecorder()
		app.routes().ServeHTTP(res, req)

		if res.Code != s.wantStatus {
			t.Fatalf("%s: status = %d, want %d: %s", s.name, res.Code, s.wantStatus, res.Body.String())
		}
		if s.wantStatus == http.StatusNoContent && res.Body.Len() != 0 {
			t.Errorf("%s: body = %q, want empty", s.name, res.Body.String())
		}
	}
}

func TestTrashRestorePurgePostErrors(t *testing.T) {
	app := newTestAppWithDB(t)
	user := createTestUser(t, app, "author@example.com", "correct horse battery")
	token, err := app.accessTokens.Create(user.ID.String())
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	endpoints := []struct {
		name   string
		method string
		suffix string
	}{
		{"trash", http.MethodDelete, ""},
		{"restore", http.MethodPost, "/restore"},
		{"purge", http.MethodDelete, "/permanent"},
	}

	cases := []struct {
		name       string
		token      string
		id         string
		wantStatus int
	}{
		{"no token", "", uuid.NewString(), http.StatusUnauthorized},
		{"not a UUID", token, "abc", http.StatusNotFound},
		{"unknown ID", token, uuid.NewString(), http.StatusNotFound},
	}

	for _, e := range endpoints {
		for _, c := range cases {
			t.Run(e.name+"/"+c.name, func(t *testing.T) {
				req := httptest.NewRequest(e.method, "/v1/admin/posts/"+c.id+e.suffix, nil)
				if c.token != "" {
					req.Header.Set("Authorization", "Bearer "+c.token)
				}
				res := httptest.NewRecorder()
				app.routes().ServeHTTP(res, req)

				if res.Code != c.wantStatus {
					t.Fatalf("status = %d, want %d: %s", res.Code, c.wantStatus, res.Body.String())
				}
			})
		}
	}
}
