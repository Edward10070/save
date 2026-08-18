package user

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/events"
	"golang.org/x/crypto/bcrypt"
)

const userEventsTopic = "audit.events"

type Service struct {
	users     UserRepository
	roles     RoleRepository
	friends   FriendRepository
	publisher bus.Publisher
	readCache UserReadCache
	cache     permissionCache
}

func NewService(users UserRepository, roles RoleRepository, publisher bus.Publisher) *Service {
	return NewServiceWithCacheAndFriends(users, roles, publisher, nil, nil)
}

type UserReadCache interface {
	Read(context.Context, string, func(context.Context) (User, error)) (User, error)
	DoubleDelete(context.Context, string, func(context.Context) error) error
}

func NewServiceWithCache(users UserRepository, roles RoleRepository, publisher bus.Publisher, readCache UserReadCache) *Service {
	return NewServiceWithCacheAndFriends(users, roles, publisher, readCache, nil)
}

func NewServiceWithFriends(users UserRepository, roles RoleRepository, publisher bus.Publisher, friends FriendRepository) *Service {
	return NewServiceWithCacheAndFriends(users, roles, publisher, nil, friends)
}

func NewServiceWithCacheAndFriends(users UserRepository, roles RoleRepository, publisher bus.Publisher, readCache UserReadCache, friends FriendRepository) *Service {
	return &Service{users: users, roles: roles, friends: friends, publisher: publisher, readCache: readCache}
}

func (s *Service) Register(ctx context.Context, username, password, displayName string) (User, error) {
	if strings.TrimSpace(username) == "" || strings.TrimSpace(password) == "" {
		return User{}, ErrInvalidUser
	}
	return s.Create(ctx, CreateUserInput{Username: username, Password: password, DisplayName: displayName, AccountType: AccountNormal, SourceService: "self-register"})
}

func (s *Service) Login(ctx context.Context, username, password, secret string, now time.Time) (AuthResult, error) {
	value, err := s.users.GetByUsername(ctx, strings.ToLower(strings.TrimSpace(username)))
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return AuthResult{}, ErrInvalidCredentials
		}
		return AuthResult{}, err
	}
	if value.Status != StatusActive || value.PasswordHash == "" || bcrypt.CompareHashAndPassword([]byte(value.PasswordHash), []byte(password)) != nil {
		if value.Status != StatusActive {
			return AuthResult{}, ErrUserDisabled
		}
		return AuthResult{}, ErrInvalidCredentials
	}
	token, expiresAt, err := SignAccessToken(secret, value.UserID, now)
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{AccessToken: token, TokenType: "Bearer", ExpiresAt: expiresAt, User: publicUser(value)}, nil
}

func (s *Service) AddFriend(ctx context.Context, userID, friendUserID string) (User, error) {
	if s.friends == nil {
		return User{}, errors.New("friend repository is not configured")
	}
	if strings.TrimSpace(userID) == "" || strings.TrimSpace(friendUserID) == "" || userID == friendUserID {
		return User{}, ErrCannotAddSelf
	}
	if _, err := s.getUser(ctx, userID); err != nil {
		return User{}, err
	}
	friend, err := s.getUser(ctx, friendUserID)
	if err != nil {
		return User{}, err
	}
	if friend.Status == StatusDisabled {
		return User{}, ErrUserDisabled
	}
	a, b, _, err := CanonicalFriendUsers(userID, friendUserID)
	if err != nil {
		return User{}, err
	}
	now := time.Now().UTC()
	if err := s.friends.CreateFriendship(ctx, Friend{FriendshipID: "fr_" + uuid.NewString(), UserA: a, UserB: b, CreatedAt: now, UpdatedAt: now}); err != nil {
		return User{}, err
	}
	return friend, nil
}

func (s *Service) ListFriends(ctx context.Context, userID string, limit int) (FriendPage, error) {
	return s.ListFriendsPage(ctx, userID, "", limit)
}

func (s *Service) ListFriendsPage(ctx context.Context, userID, cursor string, limit int) (FriendPage, error) {
	if s.friends == nil {
		return FriendPage{}, errors.New("friend repository is not configured")
	}
	if _, err := s.getUser(ctx, userID); err != nil {
		return FriendPage{}, err
	}
	var items []Friend
	var nextCursor string
	var err error
	if paged, ok := s.friends.(FriendPageRepository); ok {
		items, nextCursor, err = paged.ListFriendshipsPage(ctx, userID, cursor, normalizeLimit(limit))
	} else {
		items, err = s.friends.ListFriendships(ctx, userID, normalizeLimit(limit))
	}
	if err != nil {
		return FriendPage{}, err
	}
	page := FriendPage{Items: make([]FriendItem, 0, len(items)), NextCursor: nextCursor}
	for _, friendship := range items {
		friendID := friendship.UserA
		if friendID == userID {
			friendID = friendship.UserB
		}
		friend, err := s.Get(ctx, friendID)
		if err != nil {
			if errors.Is(err, ErrUserNotFound) {
				continue
			}
			return FriendPage{}, err
		}
		remark := friendship.RemarkA
		if userID == friendship.UserB {
			remark = friendship.RemarkB
		}
		page.Items = append(page.Items, FriendItem{User: friend, AddedAt: friendship.CreatedAt, Remark: remark})
	}
	return page, nil
}

// UpdateFriendRemark changes only the current user's local contact label.
// The friendship remains symmetric, while remarks are intentionally private
// to the user who set them.
func (s *Service) UpdateFriendRemark(ctx context.Context, userID, friendUserID, remark string) error {
	if s.friends == nil {
		return errors.New("friend repository is not configured")
	}
	if userID == "" || friendUserID == "" || userID == friendUserID {
		return ErrCannotAddSelf
	}
	if _, err := s.getUser(ctx, userID); err != nil {
		return err
	}
	if _, err := s.getUser(ctx, friendUserID); err != nil {
		return err
	}
	if _, _, _, err := CanonicalFriendUsers(userID, friendUserID); err != nil {
		return err
	}
	return s.friends.UpdateFriendRemark(ctx, userID, friendUserID, strings.TrimSpace(remark))
}

func (s *Service) SearchUsers(ctx context.Context, query string, limit int) (UserPage, error) {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return UserPage{}, ErrInvalidUser
	}
	page, err := s.users.List(ctx, ListOptions{Limit: normalizeLimit(limit)})
	if err != nil {
		return UserPage{}, err
	}
	filtered := make([]User, 0, len(page.Items))
	for _, value := range page.Items {
		if value.Status != StatusActive {
			continue
		}
		if strings.Contains(strings.ToLower(value.Username), query) || strings.Contains(strings.ToLower(value.DisplayName), query) || strings.Contains(strings.ToLower(value.Email), query) {
			filtered = append(filtered, publicUser(value))
		}
	}
	return UserPage{Items: filtered}, nil
}

func (s *Service) Create(ctx context.Context, input CreateUserInput) (User, error) {
	input = normalizeCreateInput(input)
	if !validAccountType(input.AccountType) || input.Username == "" {
		return User{}, ErrInvalidUser
	}
	if err := s.roles.EnsureBuiltinRoles(ctx); err != nil {
		return User{}, err
	}
	roleIDs := input.RoleIDs
	if len(roleIDs) == 0 {
		roleIDs = []string{DefaultRoleID(input.AccountType)}
	}
	if _, err := s.roles.GetRoles(ctx, roleIDs); err != nil {
		return User{}, err
	}
	passwordHash, err := hashPassword(input.Password)
	if err != nil {
		return User{}, err
	}
	now := time.Now().UTC()
	value := User{UserID: "usr_" + uuid.NewString(), Username: input.Username, Email: input.Email, DisplayName: input.DisplayName, AccountType: input.AccountType, Status: StatusActive, RoleIDs: roleIDs, PermissionGrants: input.Permissions, SourceService: input.SourceService, PasswordHash: passwordHash, Version: 1, CreatedAt: now, UpdatedAt: now}
	if value.DisplayName == "" {
		value.DisplayName = value.Username
	}
	if err := value.Validate(); err != nil {
		return User{}, err
	}
	if err := s.users.Create(ctx, value); err != nil {
		return User{}, err
	}
	_ = s.publish(ctx, "UserCreated", value)
	return publicUser(value), nil
}

func (s *Service) Get(ctx context.Context, userID string) (User, error) {
	value, err := s.getUser(ctx, userID)
	if err != nil {
		return User{}, err
	}
	return publicUser(value), nil
}

func (s *Service) GetByUsername(ctx context.Context, username string) (User, error) {
	value, err := s.users.GetByUsername(ctx, strings.ToLower(strings.TrimSpace(username)))
	if err != nil {
		return User{}, err
	}
	return publicUser(value), nil
}

func (s *Service) List(ctx context.Context, options ListOptions) (UserPage, error) {
	page, err := s.users.List(ctx, options)
	if err != nil {
		return UserPage{}, err
	}
	for index := range page.Items {
		page.Items[index] = publicUser(page.Items[index])
	}
	return page, nil
}

func (s *Service) Update(ctx context.Context, input UpdateUserInput) (User, error) {
	old, err := s.users.Get(ctx, input.UserID)
	if err != nil {
		return User{}, err
	}
	updated := old
	if input.Email != nil {
		updated.Email = strings.ToLower(strings.TrimSpace(*input.Email))
	}
	if input.DisplayName != nil {
		updated.DisplayName = strings.TrimSpace(*input.DisplayName)
	}
	if input.Status != nil {
		if !validStatus(*input.Status) {
			return User{}, ErrInvalidUser
		}
		updated.Status = *input.Status
	}
	if input.RoleIDs != nil {
		if _, err := s.roles.GetRoles(ctx, *input.RoleIDs); err != nil {
			return User{}, err
		}
		updated.RoleIDs = append([]string(nil), (*input.RoleIDs)...)
	}
	if input.Permissions != nil {
		updated.PermissionGrants = append([]Permission(nil), (*input.Permissions)...)
	}
	if input.Password != nil {
		updated.PasswordHash, err = hashPassword(*input.Password)
		if err != nil {
			return User{}, err
		}
	}
	updated.Version = old.Version + 1
	updated.UpdatedAt = time.Now().UTC()
	if err := updated.Validate(); err != nil {
		return User{}, err
	}
	update := func(ctx context.Context) error { return s.users.Update(ctx, updated, old.Version) }
	var updateErr error
	if s.readCache != nil {
		updateErr = s.readCache.DoubleDelete(ctx, userCacheKey(updated.UserID), update)
	} else {
		updateErr = update(ctx)
	}
	if updateErr != nil {
		return User{}, updateErr
	}
	s.cache.invalidate(updated.UserID)
	_ = s.publish(ctx, "UserUpdated", updated)
	return publicUser(updated), nil
}

func (s *Service) Disable(ctx context.Context, userID string) (User, error) {
	status := StatusDisabled
	return s.Update(ctx, UpdateUserInput{UserID: userID, Status: &status})
}

func (s *Service) CreateRole(ctx context.Context, input CreateRoleInput) (Role, error) {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		return Role{}, ErrInvalidRole
	}
	now := time.Now().UTC()
	role := Role{RoleID: "role_" + uuid.NewString(), Name: input.Name, Description: strings.TrimSpace(input.Description), Permissions: uniquePermissions(input.Permissions), Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := role.Validate(); err != nil {
		return Role{}, err
	}
	if err := s.roles.CreateRole(ctx, role); err != nil {
		return Role{}, err
	}
	return role, nil
}

func (s *Service) ListRoles(ctx context.Context) ([]Role, error) {
	if err := s.roles.EnsureBuiltinRoles(ctx); err != nil {
		return nil, err
	}
	return s.roles.ListRoles(ctx)
}

func (s *Service) CheckPermission(ctx context.Context, userID string, permission Permission) (bool, error) {
	if userID == "" || permission == "" {
		return false, ErrPermissionDenied
	}
	value, err := s.getUser(ctx, userID)
	if err != nil {
		return false, err
	}
	if value.Status == StatusDisabled {
		return false, ErrUserDisabled
	}
	if value.AccountType == AccountAdmin {
		return true, nil
	}
	if permissions, ok := s.cache.get(value); ok {
		return permissions[permission], nil
	}
	roleIDs := value.RoleIDs
	if len(roleIDs) == 0 {
		roleIDs = []string{DefaultRoleID(value.AccountType)}
	}
	roles, err := s.roles.GetRoles(ctx, roleIDs)
	if err != nil {
		return false, err
	}
	permissions := make(map[Permission]bool)
	for _, role := range roles {
		for _, item := range role.Permissions {
			permissions[item] = true
		}
	}
	for _, item := range value.PermissionGrants {
		permissions[item] = true
	}
	s.cache.set(value, permissions)
	return permissions[permission], nil
}

func (s *Service) CanMessage(ctx context.Context, senderID, recipientID string) (bool, error) {
	if senderID == recipientID {
		return false, ErrPermissionDenied
	}
	allowed, err := s.CheckPermission(ctx, senderID, PermissionIMSingleSend)
	if err != nil || !allowed {
		return false, err
	}
	recipient, err := s.getUser(ctx, recipientID)
	if err != nil {
		return false, err
	}
	if recipient.Status == StatusDisabled {
		return false, ErrUserDisabled
	}
	return true, nil
}

func (s *Service) Ping(ctx context.Context) error {
	if err := s.users.Ping(ctx); err != nil {
		return err
	}
	return s.roles.Ping(ctx)
}

func (s *Service) Close(ctx context.Context) error {
	if err := s.publisher.Close(); err != nil {
		return err
	}
	return s.users.Close(ctx)
}

func (s *Service) publish(ctx context.Context, eventType string, value User) error {
	event, err := events.New(eventType, "user-service", value.UserID, value)
	if err != nil {
		return err
	}
	return s.publisher.Publish(ctx, userEventsTopic, event)
}

func (s *Service) getUser(ctx context.Context, userID string) (User, error) {
	if s.readCache == nil {
		return s.users.Get(ctx, userID)
	}
	return s.readCache.Read(ctx, userCacheKey(userID), func(ctx context.Context) (User, error) {
		return s.users.Get(ctx, userID)
	})
}

func userCacheKey(userID string) string {
	return "user:" + userID
}

func normalizeCreateInput(input CreateUserInput) CreateUserInput {
	input.Username = strings.ToLower(strings.TrimSpace(input.Username))
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	input.SourceService = strings.TrimSpace(input.SourceService)
	input.Permissions = uniquePermissions(input.Permissions)
	return input
}

func publicUser(value User) User {
	value.PasswordConfigured = value.PasswordHash != ""
	value.PasswordHash = ""
	return value
}

func hashPassword(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	if len(value) < 8 {
		return "", errors.New("password must contain at least 8 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(value), bcrypt.DefaultCost)
	return string(hash), err
}

func uniquePermissions(values []Permission) []Permission {
	seen := make(map[Permission]struct{}, len(values))
	result := make([]Permission, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

type permissionCache struct {
	mu    sync.RWMutex
	items map[string]cachedPermissions
}

type cachedPermissions struct {
	version   int64
	expiresAt time.Time
	values    map[Permission]bool
}

func (c *permissionCache) get(value User) (map[Permission]bool, bool) {
	c.mu.RLock()
	item, ok := c.items[value.UserID]
	c.mu.RUnlock()
	if !ok || item.version != value.Version || time.Now().After(item.expiresAt) {
		return nil, false
	}
	return item.values, true
}

func (c *permissionCache) set(value User, permissions map[Permission]bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.items == nil {
		c.items = make(map[string]cachedPermissions)
	}
	c.items[value.UserID] = cachedPermissions{version: value.Version, expiresAt: time.Now().Add(30 * time.Second), values: permissions}
}

func (c *permissionCache) invalidate(userID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, userID)
}
