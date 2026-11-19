package dto_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/bit-issues/backend/internal/server/projects"
	"github.com/bit-issues/backend/internal/server/tasks"
	"github.com/go-playground/validator/v10"
)

func assertInvalid(t *testing.T, err error, field string) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected validation error on %s", field)
	}

	var errs validator.ValidationErrors
	if !errors.As(err, &errs) {
		t.Fatalf("expected validator errors, got %T: %v", err, err)
	}

	for _, e := range errs {
		if e.Field() == field && e.Tag() == "max" {
			return
		}
	}

	t.Fatalf("expected %s to fail on %s, got %v", field, "max", errs)
}

func TestDTOTags(t *testing.T) {
	t.Parallel()

	v := validator.New()
	atLimit := strings.Repeat("a", 65535)
	overLimit := strings.Repeat("a", 65536)

	if err := v.Struct(tasks.TaskCreateRequest{ProjectSlug: "p", Title: "t", Description: atLimit}); err != nil {
		t.Fatalf("create description at limit: %v", err)
	}
	assertInvalid(t, v.Struct(tasks.TaskCreateRequest{
		ProjectSlug: "p", Title: "t", Description: overLimit,
	}), "Description")

	assertInvalid(t, v.Struct(tasks.TaskUpdateRequest{Description: &overLimit}), "Description")
	assertInvalid(t, v.Struct(tasks.TaskUpdateRequest{Comment: &overLimit}), "Comment")
	assertInvalid(t, v.Struct(tasks.CommentCreateRequest{Content: overLimit}), "Content")
	assertInvalid(t, v.Struct(tasks.CommentUpdateRequest{Content: overLimit}), "Content")

	repoURL := "https://example.com/" + strings.Repeat("a", 493)
	if err := v.Struct(projects.ProjectRequest{
		Name: strings.Repeat("a", 255), RepoURL: repoURL[:512],
	}); err != nil {
		t.Fatalf("project fields at limit: %v", err)
	}
	assertInvalid(t, v.Struct(projects.ProjectRequest{
		Name: strings.Repeat("a", 256), RepoURL: "https://example.com",
	}), "Name")
	assertInvalid(t, v.Struct(projects.ProjectRequest{
		Name: "Backend Service", RepoURL: repoURL,
	}), "RepoURL")
}
