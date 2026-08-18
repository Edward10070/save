package user

import (
	"errors"
	"testing"
	"time"
)

func TestUserAndRoleValidation(t *testing.T) {
	validUser := User{UserID: "usr-1", Username: "alice", AccountType: AccountNormal, Status: StatusActive, Version: 1}
	if err := validUser.Validate(); err != nil {
		t.Fatalf("valid user: %v", err)
	}
	userCases := []User{
		{},
		{UserID: "usr-1", Username: "alice", AccountType: "UNKNOWN", Status: StatusActive, Version: 1},
		{UserID: "usr-1", Username: "alice", AccountType: AccountNormal, Status: "UNKNOWN", Version: 1},
		{UserID: "usr-1", Username: " ", AccountType: AccountNormal, Status: StatusActive, Version: 1},
	}
	for _, value := range userCases {
		if !errors.Is(value.Validate(), ErrInvalidUser) {
			t.Errorf("user %+v validation=%v", value, value.Validate())
		}
	}
	if err := (Role{}).Validate(); !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("empty role validation=%v", err)
	}
	role := Role{RoleID: "role-1", Name: "Operations", Version: 1}
	if err := role.Validate(); err != nil {
		t.Fatalf("valid role: %v", err)
	}
}

func TestDefaultRolesAndPermissionNormalization(t *testing.T) {
	cases := map[AccountType]string{
		AccountAdmin: "builtin_admin", AccountNormal: "builtin_normal", AccountInternal: "builtin_internal", AccountSystem: "builtin_system",
	}
	for accountType, want := range cases {
		if got := DefaultRoleID(accountType); got != want {
			t.Errorf("default role for %s=%q want %q", accountType, got, want)
		}
	}
	if got := DefaultRoleID("unknown"); got != "builtin_normal" {
		t.Fatalf("unknown default role=%q", got)
	}
	roles := BuiltinRoles(time.Now().UTC())
	if len(roles) != 4 {
		t.Fatalf("builtin role count=%d", len(roles))
	}
	for _, role := range roles {
		if !role.Builtin || role.Version != 1 || len(role.Permissions) == 0 {
			t.Fatalf("invalid builtin role: %+v", role)
		}
	}
	if got := uniquePermissions([]Permission{"a", "", "a", "b"}); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("unique permissions=%#v", got)
	}
}
