package main

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/kazmi/blog/api/internal/data"
	"github.com/kazmi/blog/api/internal/validator"
)

func (app *application) createPostHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title     string   `json:"title"`
		Body      string   `json:"body"`
		Tags      []string `json:"tags"`
		Published bool     `json:"published"`
	}

	if !app.readJSONOrFail(w, r, &input) {
		return
	}

	v := validator.New()

	v.Check(strings.TrimSpace(input.Title) != "", "title", "must be provided")
	v.Check(utf8.RuneCountInString(input.Title) <= 200, "title", "must not be more than 200 characters")

	v.Check(strings.TrimSpace(input.Body) != "", "body", "must be provided")

	tags := data.NormalizeTags(input.Tags)

	v.Check(len(tags) <= 10, "tags", "must not contain more than 10 tags")
	seen := make(map[string]bool, len(tags))
	for _, t := range tags {
		v.Check(t != "", "tags", "must not contain empty tags")
		v.Check(utf8.RuneCountInString(t) <= 30, "tags", "must not contain tags longer than 30 characters")
		v.Check(!strings.Contains(t, ","), "tags", "must not contain commas")
		v.Check(!seen[t], "tags", "must not contain duplicates")
		seen[t] = true
	}

	user, ok := app.contextGetUser(r)
	if !ok {
		app.serverErrorResponse(w, r, errors.New("no user in context on an authenticated route"))
		return
	}

	if !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	post := &data.Post{
		UserID: user.ID,
		Title:  input.Title,
		Slug:   data.Slugify(input.Title),
		Body:   input.Body,
		Tags:   tags,
	}
	if input.Published {
		now := time.Now()
		post.PublishedAt = &now
	}

	err := app.models.Posts.Insert(r.Context(), post)
	if err != nil {
		if errors.Is(err, data.ErrDuplicateSlug) {
			app.conflictResponse(w, r, "A post with this title already exists")
			return
		}
		app.serverErrorResponse(w, r, err)
		return
	}

	headers := http.Header{"Location": {"/v1/admin/posts/" + post.ID.String()}}

	err = app.writeJSON(w, http.StatusCreated, post, headers)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) showPostHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	post, err := app.models.Posts.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			app.notFoundResponse(w, r)
			return
		}
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, post, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}

}

func (app *application) updatePostHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	var input struct {
		Title     *string  `json:"title"`
		Body      *string  `json:"body"`
		Tags      []string `json:"tags"`
		Published *bool    `json:"published"`
	}

	if !app.readJSONOrFail(w, r, &input) {
		return
	}

	post, err := app.models.Posts.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			app.notFoundResponse(w, r)
			return
		}
		app.serverErrorResponse(w, r, err)
		return
	}

	v := validator.New()

	if input.Title != nil {
		v.Check(strings.TrimSpace(*input.Title) != "", "title", "must be provided")
		v.Check(utf8.RuneCountInString(*input.Title) <= 200, "title", "must not be more than 200 characters")
		post.Title = *input.Title
		post.Slug = data.Slugify(post.Title)
	}
	if input.Body != nil {
		v.Check(strings.TrimSpace(*input.Body) != "", "body", "must be provided")
		post.Body = *input.Body
	}
	if input.Tags != nil {
		tags := data.NormalizeTags(input.Tags)
		v.Check(len(tags) <= 10, "tags", "must not contain more than 10 tags")
		seen := make(map[string]bool, len(tags))
		for _, t := range tags {
			v.Check(t != "", "tags", "must not contain empty tags")
			v.Check(utf8.RuneCountInString(t) <= 30, "tags", "must not contain tags longer than 30 characters")
			v.Check(!strings.Contains(t, ","), "tags", "must not contain commas")
			v.Check(!seen[t], "tags", "must not contain duplicates")
			seen[t] = true
		}
		post.Tags = tags
	}
	if input.Published != nil {
		switch {
		case *input.Published && post.PublishedAt == nil:
			now := time.Now()
			post.PublishedAt = &now
		case !*input.Published:
			post.PublishedAt = nil
		}
	}

	if !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = app.models.Posts.Update(r.Context(), post)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			app.conflictResponse(w, r, "The post was changed by another request; reload it and try again")
		case errors.Is(err, data.ErrDuplicateSlug):
			app.conflictResponse(w, r, "A post with this title already exists")
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = app.writeJSON(w, http.StatusOK, post, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) listPostsHandler(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	v := validator.New()

	page := data.Pagination{
		Page:     app.readInt(qs, "page", 1, v),
		PageSize: app.readInt(qs, "page_size", 20, v),
	}

	filter := data.PostFilter{
		Deleted: app.readBool(qs, "deleted", false, v),
	}

	if data.ValidatePagination(v, page); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	posts, total, err := app.models.Posts.GetAll(r.Context(), filter, page)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	res := struct {
		Posts []*data.Post `json:"posts"`
		Total int          `json:"total"`
	}{posts, total}

	err = app.writeJSON(w, http.StatusOK, res, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) trashPostHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	err = app.models.Posts.Trash(r.Context(), id)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			app.notFoundResponse(w, r)
			return
		}
		app.serverErrorResponse(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (app *application) restorePostHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	err = app.models.Posts.Restore(r.Context(), id)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			app.notFoundResponse(w, r)
			return
		}
		app.serverErrorResponse(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (app *application) purgePostHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	err = app.models.Posts.Purge(r.Context(), id)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			app.notFoundResponse(w, r)
			return
		}
		app.serverErrorResponse(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
