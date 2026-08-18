package user

import (
	"errors"
	"testing"
	"time"
)

func TestMemoryRepositoryUsersPaginationAndVersioning(t *testing.T) {
	repository := NewMemoryRepository()
	now := time.Now().UTC().Truncate(time.Microsecond)
	values := []User{
		{UserID: "usr-1", Username: "alice", AccountType: AccountNormal, Status: StatusActive, Version: 1, CreatedAt: now, UpdatedAt: now},
		{UserID: "usr-2", Username: "bob", AccountType: AccountInternal, Status: StatusDisabled, Version: 1, CreatedAt: now.Add(time.Second), UpdatedAt: now.Add(time.Second)},
		{UserID: "usr-3", Username: "carol", AccountType: AccountNormal, Status: StatusActive, Version: 1, CreatedAt: now.Add(2 * time.Second), UpdatedAt: now.Add(2 * time.Second)},
	}
	for _, value := range values {
		if err := repository.Create(t.Context(), value); err != nil {
			t.Fatalf("create %s: %v", value.UserID, err)
		}
	}
	duplicate := values[0]
	duplicate.UserID = "usr-duplicate"
	if err := repository.Create(t.Context(), duplicate); !errors.Is(err, ErrUserAlreadyExists) {
		t.Fatalf("duplicate create=%v", err)
	}
	if got, err := repository.GetByUsername(t.Context(), "alice"); err != nil || got.UserID != "usr-1" {
		t.Fatalf("get by username value=%+v err=%v", got, err)
	}
	if got, err := repository.Get(t.Context(), "usr-1"); err != nil || got.Username != "alice" {
		t.Fatalf("get user=%+v err=%v", got, err)
	}

	page, err := repository.List(t.Context(), ListOptions{Limit: 1})
	if err != nil || len(page.Items) != 1 || page.Items[0].UserID != "usr-3" || page.NextCursor == "" {
		t.Fatalf("first page=%+v err=%v", page, err)
	}
	next, err := repository.List(t.Context(), ListOptions{Limit: 1, Cursor: page.NextCursor})
	if err != nil || len(next.Items) != 1 || next.Items[0].UserID != "usr-2" || next.NextCursor == "" {
		t.Fatalf("second page=%+v err=%v", next, err)
	}
	last, err := repository.List(t.Context(), ListOptions{Limit: 1, Cursor: next.NextCursor})
	if err != nil || len(last.Items) != 1 || last.Items[0].UserID != "usr-1" || last.NextCursor != "" {
		t.Fatalf("last page=%+v err=%v", last, err)
	}
	if _, err := repository.List(t.Context(), ListOptions{Cursor: "bad-cursor"}); err == nil {
		t.Fatal("invalid cursor should fail")
	}
	filtered, err := repository.List(t.Context(), ListOptions{AccountType: AccountInternal, Status: StatusDisabled})
	if err != nil || len(filtered.Items) != 1 || filtered.Items[0].UserID != "usr-2" {
		t.Fatalf("filtered users=%+v err=%v", filtered, err)
	}

	updated := values[0]
	updated.DisplayName = "Alice"
	updated.Version = 2
	if err := repository.Update(t.Context(), updated, 1); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := repository.Update(t.Context(), updated, 1); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("stale update=%v", err)
	}
	if err := repository.Update(t.Context(), User{UserID: "missing"}, 1); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("missing update=%v", err)
	}
}

func TestMemoryRepositoryRoles(t *testing.T) {
	repository := NewMemoryRepository()
	if err := repository.EnsureBuiltinRoles(t.Context()); err != nil {
		t.Fatal(err)
	}
	roles, err := repository.ListRoles(t.Context())
	if err != nil || len(roles) != 4 {
		t.Fatalf("builtin roles=%d err=%v", len(roles), err)
	}
	role := Role{RoleID: "role-custom", Name: "Custom", Version: 1}
	if err := repository.CreateRole(t.Context(), role); err != nil {
		t.Fatal(err)
	}
	if err := repository.CreateRole(t.Context(), role); !errors.Is(err, ErrRoleAlreadyExists) {
		t.Fatalf("duplicate role=%v", err)
	}
	if got, err := repository.GetRoles(t.Context(), []string{"role-custom"}); err != nil || len(got) != 1 || got[0].RoleID != role.RoleID {
		t.Fatalf("get custom role=%+v err=%v", got, err)
	}
	if _, err := repository.GetRoles(t.Context(), []string{"missing"}); !errors.Is(err, ErrRoleNotFound) {
		t.Fatalf("missing role=%v", err)
	}
}
