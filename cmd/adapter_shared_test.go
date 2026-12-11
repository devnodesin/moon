package main

import (
	"reflect"
	"testing"
)

// ---------------------------------------------------------------------------
// buildWhereClause – full-text search
// ---------------------------------------------------------------------------

func TestBuildWhereClause_Search_CaseInsensitive(t *testing.T) {
	opts := QueryOptions{
		Filters:      []Filter{{Field: "active", Op: "eq", Value: 1}},
		Search:       "RaVi",
		SearchFields: []string{"name", "company"},
	}

	where, args := buildWhereClause(opts)

	wantWhere := ` WHERE "active" = ? AND (LOWER("name") LIKE LOWER(?) OR LOWER("company") LIKE LOWER(?))`
	if where != wantWhere {
		t.Fatalf("where clause:\n got: %s\nwant: %s", where, wantWhere)
	}

	wantArgs := []any{1, "%RaVi%", "%RaVi%"}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("args: got %#v, want %#v", args, wantArgs)
	}
}

func TestBuildWhereClause_Search_NoFields(t *testing.T) {
	opts := QueryOptions{Search: "ravi"}

	where, args := buildWhereClause(opts)
	if where != "" || len(args) != 0 {
		t.Fatalf("search without search fields must be ignored, got where=%q args=%#v", where, args)
	}
}
