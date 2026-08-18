package user

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestPlanLegacyUsernameMigrationKeepsFirstAndMakesDuplicatesUnique(t *testing.T) {
	created := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)
	changes := planLegacyUsernameMigration([]User{
		{UserID: "usr_first", Username: " Admin ", CreatedAt: created},
		{UserID: "usr_second", Username: "admin", CreatedAt: created.Add(time.Second)},
		{UserID: "usr_third", Username: "alice", CreatedAt: created.Add(2 * time.Second)},
		{UserID: "usr_fourth", Username: "ALICE", CreatedAt: created.Add(3 * time.Second)},
	})

	if len(changes) != 3 {
		t.Fatalf("changes=%d, want 3", len(changes))
	}
	if changes[0].UserID != "usr_first" || changes[0].To != "admin" {
		t.Fatalf("first change=%+v, want canonical admin normalization", changes[0])
	}
	if changes[1].UserID != "usr_second" || changes[1].To != "admin__legacy_second" {
		t.Fatalf("second change=%+v, want deterministic legacy username", changes[1])
	}
	if changes[2].UserID != "usr_fourth" || changes[2].To != "alice__legacy_fourth" {
		t.Fatalf("fourth change=%+v, want deterministic legacy username", changes[2])
	}
}

func TestPlanLegacyUsernameMigrationAvoidsGeneratedNameCollision(t *testing.T) {
	changes := planLegacyUsernameMigration([]User{
		{UserID: "usr_first", Username: "admin"},
		{UserID: "usr_second", Username: "admin"},
		{UserID: "usr_third", Username: "admin__legacy_second"},
	})

	if len(changes) != 1 {
		t.Fatalf("changes=%d, want 1", len(changes))
	}
	if changes[0].To != "admin__legacy_second_2" {
		t.Fatalf("duplicate change=%q, want collision-safe suffix", changes[0].To)
	}
}

func TestPlanLegacyRoleMigrationKeepsCanonicalRoleAndRenamesDuplicates(t *testing.T) {
	created := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)
	firstID := primitive.NewObjectID()
	secondID := primitive.NewObjectID()
	changes := planLegacyRoleMigration([]legacyRoleDocument{
		{ID: firstID, Role: Role{RoleID: "builtin_admin", Name: "Administrator", CreatedAt: created}},
		{ID: secondID, Role: Role{RoleID: "builtin_admin", Name: "Administrator", CreatedAt: created.Add(time.Second)}},
	})

	if len(changes) != 1 {
		t.Fatalf("changes=%d, want 1", len(changes))
	}
	if changes[0].DocumentID != secondID {
		t.Fatalf("changed document=%s, want %s", changes[0].DocumentID.Hex(), secondID.Hex())
	}
	if changes[0].ToRoleID != "builtin_admin__legacy_"+secondID.Hex() {
		t.Fatalf("role id=%q, want deterministic legacy id", changes[0].ToRoleID)
	}
	if changes[0].ToName != "Administrator (legacy "+secondID.Hex()+")" {
		t.Fatalf("role name=%q, want deterministic legacy name", changes[0].ToName)
	}
}

func TestLegacyRoleDocumentBSONInline(t *testing.T) {
	original := legacyRoleDocument{ID: primitive.NewObjectID(), Role: Role{RoleID: "builtin_admin", Name: "Administrator", Builtin: true, Version: 1}}
	encoded, err := bson.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var decoded legacyRoleDocument
	if err := bson.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.RoleID != original.RoleID || decoded.Name != original.Name || !decoded.Builtin || decoded.Version != original.Version {
		t.Fatalf("decoded role=%+v, want %+v", decoded.Role, original.Role)
	}
}

func TestClassifyBuiltinRole(t *testing.T) {
	role, ok := classifyBuiltinRole([]Permission{PermissionIMSingleSend, PermissionUserReadSelf, PermissionSystemNoticeRead, PermissionIMSingleRead})
	if !ok || role.RoleID != "builtin_normal" {
		t.Fatalf("role=%+v ok=%v, want builtin_normal", role, ok)
	}
	if _, ok := classifyBuiltinRole([]Permission{PermissionUserRead}); ok {
		t.Fatal("custom permission set was classified as builtin")
	}
}
