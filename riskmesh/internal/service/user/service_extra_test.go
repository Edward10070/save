package user

import (
	"context"
	"errors"
	"testing"

	"github.com/riskmesh/riskmesh/pkg/events"
)

type userTestPublisher struct {
	events   []string
	closed   bool
	closeErr error
}

func (p *userTestPublisher) Publish(_ context.Context, topic string, _ events.Envelope) error {
	p.events = append(p.events, topic)
	return nil
}

func (p *userTestPublisher) Close() error {
	p.closed = true
	return p.closeErr
}

type userTestCache struct {
	reads         int
	doubleDeletes int
}

func (c *userTestCache) Read(ctx context.Context, _ string, load func(context.Context) (User, error)) (User, error) {
	c.reads++
	return load(ctx)
}

func (c *userTestCache) DoubleDelete(ctx context.Context, _ string, mutation func(context.Context) error) error {
	c.doubleDeletes++
	return mutation(ctx)
}

func TestServiceReadsRolesAndUsesReadCache(t *testing.T) {
	repository := NewMemoryRepository()
	publisher := &userTestPublisher{}
	readCache := &userTestCache{}
	service := NewServiceWithCache(repository, repository, publisher, readCache)
	created, err := service.Create(t.Context(), CreateUserInput{Username: " Alice ", AccountType: AccountNormal, Permissions: []Permission{"custom", "custom"}})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	if created.Username != "alice" || len(created.PermissionGrants) != 1 || created.PasswordHash != "" || len(publisher.events) != 1 {
		t.Fatalf("created user=%+v events=%v", created, publisher.events)
	}
	if _, err := service.Get(t.Context(), created.UserID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.GetByUsername(t.Context(), " ALICE "); err != nil {
		t.Fatalf("get by username: %v", err)
	}
	if readCache.reads != 1 {
		t.Fatalf("read cache reads=%d want 1", readCache.reads)
	}
	page, err := service.List(t.Context(), ListOptions{})
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("list page=%+v err=%v", page, err)
	}
	name := "Alice Updated"
	if _, err := service.Update(t.Context(), UpdateUserInput{UserID: created.UserID, DisplayName: &name}); err != nil {
		t.Fatalf("update: %v", err)
	}
	if readCache.doubleDeletes != 1 || len(publisher.events) != 2 {
		t.Fatalf("cache deletes=%d events=%v", readCache.doubleDeletes, publisher.events)
	}

	role, err := service.CreateRole(t.Context(), CreateRoleInput{Name: " Operations ", Permissions: []Permission{"a", "a", ""}})
	if err != nil || role.Name != "Operations" || len(role.Permissions) != 1 {
		t.Fatalf("create role=%+v err=%v", role, err)
	}
	roles, err := service.ListRoles(t.Context())
	if err != nil || len(roles) != 5 {
		t.Fatalf("list roles=%d err=%v", len(roles), err)
	}
	if _, err := service.CreateRole(t.Context(), CreateRoleInput{}); !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("invalid role=%v", err)
	}
	if err := service.Ping(t.Context()); err != nil {
		t.Fatalf("ping: %v", err)
	}
	if err := service.Close(t.Context()); err != nil || !publisher.closed {
		t.Fatalf("close err=%v closed=%v", err, publisher.closed)
	}
}

func TestServiceRejectsInvalidAndDisabledOperations(t *testing.T) {
	service := newTestService()
	if _, err := service.Create(t.Context(), CreateUserInput{Username: "bad", AccountType: "UNKNOWN"}); !errors.Is(err, ErrInvalidUser) {
		t.Fatalf("invalid account type=%v", err)
	}
	if _, err := service.Create(t.Context(), CreateUserInput{Username: "bad", AccountType: AccountNormal, Password: "short"}); err == nil {
		t.Fatal("short password should fail")
	}
	value, err := service.Create(t.Context(), CreateUserInput{Username: "disabled", AccountType: AccountNormal})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Disable(t.Context(), value.UserID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CanMessage(t.Context(), value.UserID, "missing"); !errors.Is(err, ErrUserDisabled) {
		t.Fatalf("disabled sender=%v", err)
	}
	if _, err := service.CheckPermission(t.Context(), value.UserID, PermissionUserRead); !errors.Is(err, ErrUserDisabled) {
		t.Fatalf("invalid permission request=%v", err)
	}
	if page, err := service.List(t.Context(), ListOptions{}); err != nil || len(page.Items) == 0 {
		t.Fatalf("list users=%+v err=%v", page, err)
	}
}
