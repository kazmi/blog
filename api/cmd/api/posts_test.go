package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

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
