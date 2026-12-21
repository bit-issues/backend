package feed_test

import (
	"reflect"
	"testing"

	"github.com/bit-issues/backend/internal/feed"
)

func TestDeriveChanges(t *testing.T) {
	t.Parallel()

	older := map[string]*string{
		"title":    new("Old title"),
		"status":   new("Open"),
		"assignee": new("3"),
		"due_date": new("2026-11-01"),
	}
	newer := map[string]*string{
		"title":       new("Old title"), // unchanged - no pair
		"status":      new("In Progress"),
		"assignee":    nil, // cleared
		"due_date":    new("2026-12-31"),
		"description": new("fresh"), // missing in older
	}

	got := feed.DeriveChangesForTest(newer, older)
	// Sorted-key order: assignee, description, due_date, status.
	want := []feed.FieldChange{
		{Field: "assignee", OldValue: new("3"), NewValue: nil},
		{Field: "description", OldValue: nil, NewValue: new("fresh")},
		{Field: "due_date", OldValue: new("2026-11-01"), NewValue: new("2026-12-31")},
		{Field: "status", OldValue: new("Open"), NewValue: new("In Progress")},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DeriveChanges mismatch\n got: %#v\nwant: %#v", got, want)
	}
}

func TestDeriveChangesNoDifferences(t *testing.T) {
	t.Parallel()

	payload := map[string]*string{"status": new("Open")}
	if got := feed.DeriveChangesForTest(payload, payload); len(got) != 0 {
		t.Errorf("expected no changes, got %#v", got)
	}
}
