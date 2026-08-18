package user

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/riskmesh/riskmesh/pkg/mongostore"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	userIdentityMigrationID   = "user-global-identity-v1"
	userEmailIndexMigrationID = "user-email-index-v1"
	roleIdentityMigrationID   = "role-global-identity-v1"
	userMigrationLease        = 10 * time.Minute
)

// userStorageMigration is also used as a small distributed lease. This keeps
// a rolling deployment from running the legacy user migration concurrently on
// every replica.
type userStorageMigration struct {
	ID          string    `bson:"_id"`
	State       string    `bson:"state"`
	Owner       string    `bson:"owner"`
	LeaseUntil  time.Time `bson:"leaseUntil,omitempty"`
	CompletedAt time.Time `bson:"completedAt,omitempty"`
}

type legacyUsernameChange struct {
	UserID string
	From   string
	To     string
}

type legacyRoleDocument struct {
	ID   primitive.ObjectID `bson:"_id"`
	Role `bson:",inline"`
}

type legacyRoleChange struct {
	DocumentID primitive.ObjectID
	FromRoleID string
	ToRoleID   string
	FromName   string
	ToName     string
}

func (r *MongoRepository) migrateLegacyUsers(ctx context.Context) error {
	owner := uuid.NewString()
	if err := r.acquireStorageMigrationLease(ctx, userIdentityMigrationID, owner); err != nil {
		return err
	}

	if err := r.dropLegacyUserIndexes(ctx); err != nil {
		return r.failStorageMigration(ctx, userIdentityMigrationID, owner, err)
	}
	users, err := r.users.Find(ctx, bson.M{})
	if err != nil {
		return r.failStorageMigration(ctx, userIdentityMigrationID, owner, err)
	}
	for _, change := range planLegacyUsernameMigration(users) {
		_, err := r.users.Collection().UpdateOne(ctx, bson.M{"userId": change.UserID}, bson.M{
			"$set":   bson.M{"username": change.To},
			"$unset": bson.M{"tenantId": ""},
		})
		if err != nil {
			return r.failStorageMigration(ctx, userIdentityMigrationID, owner, err)
		}
	}
	// Documents whose username was already unique still need the old field
	// removed. It is not part of the current user model or query contract.
	if _, err := r.users.Collection().UpdateMany(ctx, bson.M{}, bson.M{"$unset": bson.M{"tenantId": ""}}); err != nil {
		return r.failStorageMigration(ctx, userIdentityMigrationID, owner, err)
	}
	if _, err := r.migrations.Collection().UpdateOne(ctx, bson.M{"_id": userIdentityMigrationID, "owner": owner}, bson.M{
		"$set":   bson.M{"state": "completed", "completedAt": time.Now().UTC()},
		"$unset": bson.M{"leaseUntil": ""},
	}); err != nil {
		return r.failStorageMigration(ctx, userIdentityMigrationID, owner, err)
	}
	return nil
}

func (r *MongoRepository) migrateUserEmailIndex(ctx context.Context) error {
	owner := uuid.NewString()
	if err := r.acquireStorageMigrationLease(ctx, userEmailIndexMigrationID, owner); err != nil {
		return err
	}
	if _, err := r.users.Collection().Indexes().DropOne(ctx, "email_1"); err != nil && !isMongoIndexNotFound(err) {
		return r.failStorageMigration(ctx, userEmailIndexMigrationID, owner, err)
	}
	if _, err := r.migrations.Collection().UpdateOne(ctx, bson.M{"_id": userEmailIndexMigrationID, "owner": owner}, bson.M{
		"$set":   bson.M{"state": "completed", "completedAt": time.Now().UTC()},
		"$unset": bson.M{"leaseUntil": ""},
	}); err != nil {
		return r.failStorageMigration(ctx, userEmailIndexMigrationID, owner, err)
	}
	return nil
}

func planLegacyUsernameMigration(users []User) []legacyUsernameChange {
	ordered := append([]User(nil), users...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].CreatedAt.Equal(ordered[j].CreatedAt) {
			return ordered[i].UserID < ordered[j].UserID
		}
		if ordered[i].CreatedAt.IsZero() {
			return false
		}
		if ordered[j].CreatedAt.IsZero() {
			return true
		}
		return ordered[i].CreatedAt.Before(ordered[j].CreatedAt)
	})

	baseCounts := make(map[string]int, len(ordered))
	for _, value := range ordered {
		base := strings.ToLower(strings.TrimSpace(value.Username))
		if base == "" {
			base = "legacy"
		}
		baseCounts[base]++
	}
	reserved := make(map[string]struct{}, len(baseCounts))
	for base := range baseCounts {
		reserved[base] = struct{}{}
	}
	used := make(map[string]struct{}, len(ordered))
	changes := make([]legacyUsernameChange, 0)
	for _, value := range ordered {
		base := strings.ToLower(strings.TrimSpace(value.Username))
		if base == "" {
			base = "legacy"
		}
		candidate := base
		if _, exists := used[candidate]; exists {
			candidate = legacyUsername(base, value.UserID, used, reserved)
		}
		used[candidate] = struct{}{}
		if value.Username != candidate {
			changes = append(changes, legacyUsernameChange{UserID: value.UserID, From: value.Username, To: candidate})
		}
	}
	return changes
}

func (r *MongoRepository) migrateLegacyRoles(ctx context.Context) error {
	owner := uuid.NewString()
	if err := r.acquireStorageMigrationLease(ctx, roleIdentityMigrationID, owner); err != nil {
		return err
	}
	if err := r.dropLegacyRoleIndexes(ctx); err != nil {
		return r.failStorageMigration(ctx, roleIdentityMigrationID, owner, err)
	}
	cursor, err := r.roles.Collection().Find(ctx, bson.M{})
	if err != nil {
		return r.failStorageMigration(ctx, roleIdentityMigrationID, owner, err)
	}
	defer cursor.Close(ctx)
	var documents []legacyRoleDocument
	if err := cursor.All(ctx, &documents); err != nil {
		return r.failStorageMigration(ctx, roleIdentityMigrationID, owner, err)
	}
	for _, change := range planLegacyRoleMigration(documents) {
		set := bson.M{}
		if change.FromRoleID != change.ToRoleID {
			set["roleId"] = change.ToRoleID
		}
		if change.FromName != change.ToName {
			set["name"] = change.ToName
		}
		if len(set) == 0 {
			continue
		}
		if _, err := r.roles.Collection().UpdateOne(ctx, bson.M{"_id": change.DocumentID}, bson.M{
			"$set":   set,
			"$unset": bson.M{"tenantId": ""},
		}); err != nil {
			return r.failStorageMigration(ctx, roleIdentityMigrationID, owner, err)
		}
	}
	if _, err := r.roles.Collection().UpdateMany(ctx, bson.M{}, bson.M{"$unset": bson.M{"tenantId": ""}}); err != nil {
		return r.failStorageMigration(ctx, roleIdentityMigrationID, owner, err)
	}
	if _, err := r.migrations.Collection().UpdateOne(ctx, bson.M{"_id": roleIdentityMigrationID, "owner": owner}, bson.M{
		"$set":   bson.M{"state": "completed", "completedAt": time.Now().UTC()},
		"$unset": bson.M{"leaseUntil": ""},
	}); err != nil {
		return r.failStorageMigration(ctx, roleIdentityMigrationID, owner, err)
	}
	return nil
}

// repairLegacyRoleLabels repairs the labels produced by the first rollout of
// the tenant-removal migration. The old role permissions were preserved, so
// the role type can be recovered without deleting or merging any document.
func (r *MongoRepository) repairLegacyRoleLabels(ctx context.Context) error {
	cursor, err := r.roles.Collection().Find(ctx, bson.M{"roleId": bson.M{"$regex": "^role_legacy"}})
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)
	var documents []legacyRoleDocument
	if err := cursor.All(ctx, &documents); err != nil {
		return err
	}
	for _, document := range documents {
		template, ok := classifyBuiltinRole(document.Permissions)
		if !ok {
			continue
		}
		suffix := document.ID.Hex()
		roleID := template.RoleID + "__legacy_" + suffix
		name := template.Name + " (legacy " + suffix + ")"
		if _, err := r.roles.Collection().UpdateOne(ctx, bson.M{"_id": document.ID}, bson.M{"$set": bson.M{"roleId": roleID, "name": name}}); err != nil {
			return err
		}
	}
	return nil
}

func classifyBuiltinRole(permissions []Permission) (Role, bool) {
	actual := make(map[Permission]struct{}, len(permissions))
	for _, permission := range permissions {
		actual[permission] = struct{}{}
	}
	for _, template := range BuiltinRoles(time.Time{}) {
		if len(actual) != len(template.Permissions) {
			continue
		}
		matches := true
		for _, permission := range template.Permissions {
			if _, ok := actual[permission]; !ok {
				matches = false
				break
			}
		}
		if matches {
			return template, true
		}
	}
	// Older installations used the pre-group normal role. Keep migration
	// classification backward compatible so those documents retain the
	// builtin identity and receive the new permissions on upgrade.
	legacyNormal := []Permission{PermissionUserReadSelf, PermissionIMSingleRead, PermissionIMSingleSend, PermissionSystemNoticeRead}
	if len(actual) == len(legacyNormal) {
		matches := true
		for _, permission := range legacyNormal {
			if _, ok := actual[permission]; !ok {
				matches = false
				break
			}
		}
		if matches {
			for _, role := range BuiltinRoles(time.Time{}) {
				if role.RoleID == "builtin_normal" {
					return role, true
				}
			}
		}
	}
	return Role{}, false
}

func planLegacyRoleMigration(documents []legacyRoleDocument) []legacyRoleChange {
	ordered := append([]legacyRoleDocument(nil), documents...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].CreatedAt.Equal(ordered[j].CreatedAt) {
			return ordered[i].ID.Hex() < ordered[j].ID.Hex()
		}
		if ordered[i].CreatedAt.IsZero() {
			return false
		}
		if ordered[j].CreatedAt.IsZero() {
			return true
		}
		return ordered[i].CreatedAt.Before(ordered[j].CreatedAt)
	})

	reservedIDs := make(map[string]struct{}, len(ordered))
	reservedNames := make(map[string]struct{}, len(ordered))
	for _, document := range ordered {
		reservedIDs[legacyRoleID(document.RoleID)] = struct{}{}
		reservedNames[legacyRoleName(document.Name)] = struct{}{}
	}
	usedIDs := make(map[string]struct{}, len(ordered))
	usedNames := make(map[string]struct{}, len(ordered))
	changes := make([]legacyRoleChange, 0)
	for _, document := range ordered {
		baseID := legacyRoleID(document.RoleID)
		baseName := legacyRoleName(document.Name)
		roleID := baseID
		name := baseName
		if _, exists := usedIDs[roleID]; exists {
			roleID = legacyRoleIdentifier(baseID, document.ID.Hex(), usedIDs, reservedIDs)
		}
		if _, exists := usedNames[name]; exists {
			name = legacyRoleDisplayName(baseName, document.ID.Hex(), usedNames, reservedNames)
		}
		usedIDs[roleID] = struct{}{}
		usedNames[name] = struct{}{}
		if document.RoleID != roleID || document.Name != name {
			changes = append(changes, legacyRoleChange{DocumentID: document.ID, FromRoleID: document.RoleID, ToRoleID: roleID, FromName: document.Name, ToName: name})
		}
	}
	return changes
}

func legacyRoleID(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "role_legacy"
	}
	return value
}

func legacyRoleName(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "Legacy Role"
	}
	return value
}

func legacyRoleIdentifier(base, suffix string, used, reserved map[string]struct{}) string {
	candidate := base + "__legacy_" + suffix
	for index := 2; ; index++ {
		_, usedAlready := used[candidate]
		_, reservedAlready := reserved[candidate]
		if !usedAlready && !reservedAlready {
			return candidate
		}
		candidate = base + "__legacy_" + suffix + "_" + strconv.Itoa(index)
	}
}

func legacyRoleDisplayName(base, suffix string, used, reserved map[string]struct{}) string {
	candidate := base + " (legacy " + suffix + ")"
	for index := 2; ; index++ {
		_, usedAlready := used[candidate]
		_, reservedAlready := reserved[candidate]
		if !usedAlready && !reservedAlready {
			return candidate
		}
		candidate = base + " (legacy " + suffix + " " + strconv.Itoa(index) + ")"
	}
}

func legacyUsername(base, userID string, used, reserved map[string]struct{}) string {
	suffix := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(userID)), "usr_")
	if suffix == "" {
		suffix = "account"
	}
	candidate := base + "__legacy_" + suffix
	for index := 2; ; index++ {
		_, usedAlready := used[candidate]
		_, reservedAlready := reserved[candidate]
		if !usedAlready && !reservedAlready {
			return candidate
		}
		candidate = base + "__legacy_" + suffix + "_" + strconv.Itoa(index)
	}
}

func (r *MongoRepository) acquireStorageMigrationLease(ctx context.Context, migrationID, owner string) error {
	for {
		now := time.Now().UTC()
		current, err := r.migrations.FindOne(ctx, bson.M{"_id": migrationID})
		if err == nil {
			if current.State == "completed" {
				return nil
			}
			if current.LeaseUntil.After(now) {
				if err := waitForUserMigration(ctx, 200*time.Millisecond); err != nil {
					return err
				}
				continue
			}
			result, updateErr := r.migrations.Collection().UpdateOne(ctx,
				bson.M{"_id": migrationID, "state": bson.M{"$ne": "completed"}, "$or": bson.A{
					bson.M{"leaseUntil": bson.M{"$exists": false}},
					bson.M{"leaseUntil": bson.M{"$lte": now}},
				}},
				bson.M{"$set": bson.M{"state": "running", "owner": owner, "leaseUntil": now.Add(userMigrationLease)}},
			)
			if updateErr != nil {
				return updateErr
			}
			if result.MatchedCount == 1 {
				return nil
			}
			continue
		}
		if !mongostore.IsNotFound(err) {
			return err
		}

		_, insertErr := r.migrations.Collection().InsertOne(ctx, userStorageMigration{
			ID:         migrationID,
			State:      "running",
			Owner:      owner,
			LeaseUntil: now.Add(userMigrationLease),
		})
		if insertErr == nil {
			return nil
		}
		if !mongostore.IsDuplicate(insertErr) {
			return insertErr
		}
	}
}

func waitForUserMigration(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (r *MongoRepository) failStorageMigration(ctx context.Context, migrationID, owner string, migrationErr error) error {
	_, _ = r.migrations.Collection().UpdateOne(ctx, bson.M{"_id": migrationID, "owner": owner}, bson.M{
		"$set": bson.M{"state": "failed", "leaseUntil": time.Now().UTC()},
	})
	return migrationErr
}

func (r *MongoRepository) dropLegacyUserIndexes(ctx context.Context) error {
	for _, name := range []string{
		"tenantId_1_userId_1",
		"tenantId_1_username_1",
		"tenantId_1_accountType_1_status_1_createdAt_-1_userId_-1",
		"tenantId_1_email_1",
	} {
		if _, err := r.users.Collection().Indexes().DropOne(ctx, name); err != nil && !isMongoIndexNotFound(err) {
			return err
		}
	}
	return nil
}

func (r *MongoRepository) dropLegacyRoleIndexes(ctx context.Context) error {
	for _, name := range []string{
		"tenantId_1_roleId_1",
		"tenantId_1_name_1",
	} {
		if _, err := r.roles.Collection().Indexes().DropOne(ctx, name); err != nil && !isMongoIndexNotFound(err) {
			return err
		}
	}
	return nil
}

func isMongoIndexNotFound(err error) bool {
	if err == nil {
		return false
	}
	var commandErr mongo.CommandError
	if errors.As(err, &commandErr) && commandErr.Code == 27 {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "index not found")
}
