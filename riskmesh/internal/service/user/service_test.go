package user

import (
	"testing"

	"github.com/riskmesh/riskmesh/pkg/bus"
)

func newTestService() *Service {
	repository := NewMemoryRepository()
	return NewServiceWithFriends(repository, repository, bus.NoopPublisher{}, repository)
}

func TestAccountTypesAndPermissions(t *testing.T) {
	service := newTestService()
	admin, err := service.Create(t.Context(), CreateUserInput{Username: "admin", AccountType: AccountAdmin, Password: "admin-pass-123"})
	if err != nil {
		t.Fatalf("create admin: %v", err)
	}
	normal, err := service.Create(t.Context(), CreateUserInput{Username: "Alice", AccountType: AccountNormal, Password: "normal-pass-123"})
	if err != nil {
		t.Fatalf("create normal: %v", err)
	}
	system, err := service.Create(t.Context(), CreateUserInput{Username: "risk-service", AccountType: AccountSystem, SourceService: "risk-service"})
	if err != nil {
		t.Fatalf("create system: %v", err)
	}
	if normal.Username != "alice" || !admin.PasswordConfigured {
		t.Fatalf("normalization/password metadata failed: normal=%+v admin=%+v", normal, admin)
	}

	checks := []struct {
		name       string
		userID     string
		permission Permission
		want       bool
	}{
		{"admin manages users", admin.UserID, PermissionUserManage, true},
		{"normal sends single chat", normal.UserID, PermissionIMSingleSend, true},
		{"normal cannot manage users", normal.UserID, PermissionUserManage, false},
		{"system sends notice", system.UserID, PermissionSystemNoticeSend, true},
		{"system cannot manage roles", system.UserID, PermissionRoleManage, false},
	}
	for _, check := range checks {
		allowed, err := service.CheckPermission(t.Context(), check.userID, check.permission)
		if err != nil {
			t.Fatalf("%s: %v", check.name, err)
		}
		if allowed != check.want {
			t.Errorf("%s: allowed=%v want=%v", check.name, allowed, check.want)
		}
	}

	allowed, err := service.CanMessage(t.Context(), normal.UserID, admin.UserID)
	if err != nil || !allowed {
		t.Fatalf("normal should be able to single-chat admin: allowed=%v err=%v", allowed, err)
	}
	if allowed, err := service.CanMessage(t.Context(), normal.UserID, normal.UserID); err == nil || allowed {
		t.Fatalf("self chat must be rejected: allowed=%v err=%v", allowed, err)
	}
}

func TestDisableInvalidatesPermission(t *testing.T) {
	service := newTestService()
	value, err := service.Create(t.Context(), CreateUserInput{Username: "internal", AccountType: AccountInternal})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	allowed, err := service.CheckPermission(t.Context(), value.UserID, PermissionIMSingleSend)
	if err != nil || !allowed {
		t.Fatalf("permission before disable: allowed=%v err=%v", allowed, err)
	}
	if _, err := service.Disable(t.Context(), value.UserID); err != nil {
		t.Fatalf("disable user: %v", err)
	}
	if allowed, err := service.CheckPermission(t.Context(), value.UserID, PermissionIMSingleSend); err != ErrUserDisabled || allowed {
		t.Fatalf("disabled user permission result: allowed=%v err=%v", allowed, err)
	}
}

func TestUserUpdateUsesOptimisticVersion(t *testing.T) {
	repository := NewMemoryRepository()
	service := NewService(repository, repository, bus.NoopPublisher{})
	value, err := service.Create(t.Context(), CreateUserInput{Username: "versioned", AccountType: AccountNormal})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	name := "first update"
	updated, err := service.Update(t.Context(), UpdateUserInput{UserID: value.UserID, DisplayName: &name})
	if err != nil || updated.Version != 2 {
		t.Fatalf("first update: value=%+v err=%v", updated, err)
	}
	if err := repository.Update(t.Context(), updated, 1); err != ErrVersionConflict {
		t.Fatalf("stale update error=%v want=%v", err, ErrVersionConflict)
	}
}

func TestContactRemarkIsPrivatePerUser(t *testing.T) {
	service := newTestService()
	alice, err := service.Create(t.Context(), CreateUserInput{Username: "contact-alice", AccountType: AccountNormal})
	if err != nil {
		t.Fatal(err)
	}
	bob, err := service.Create(t.Context(), CreateUserInput{Username: "contact-bob", AccountType: AccountNormal})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.AddFriend(t.Context(), alice.UserID, bob.UserID); err != nil {
		t.Fatal(err)
	}
	if err := service.UpdateFriendRemark(t.Context(), alice.UserID, bob.UserID, "交易对手"); err != nil {
		t.Fatal(err)
	}
	page, err := service.ListFriends(t.Context(), alice.UserID, 10)
	if err != nil || len(page.Items) != 1 || page.Items[0].Remark != "交易对手" {
		t.Fatalf("alice contacts err=%v page=%+v", err, page)
	}
	page, err = service.ListFriends(t.Context(), bob.UserID, 10)
	if err != nil || len(page.Items) != 1 || page.Items[0].Remark != "" {
		t.Fatalf("bob contacts err=%v page=%+v", err, page)
	}
}
