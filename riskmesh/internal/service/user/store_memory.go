package user

import (
	"context"
	"sort"
	"sync"
	"time"
)

type MemoryRepository struct {
	mu      sync.RWMutex
	users   map[string]User
	roles   map[string]Role
	friends map[string]Friend
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{users: make(map[string]User), roles: make(map[string]Role), friends: make(map[string]Friend)}
}

func (r *MemoryRepository) Create(_ context.Context, value User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.users {
		if existing.Username == value.Username {
			return ErrUserAlreadyExists
		}
	}
	r.users[value.UserID] = value
	return nil
}

func (r *MemoryRepository) Get(_ context.Context, userID string) (User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.users[userID]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return value, nil
}

func (r *MemoryRepository) GetByUsername(_ context.Context, username string) (User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, value := range r.users {
		if value.Username == username {
			return value, nil
		}
	}
	return User{}, ErrUserNotFound
}

func (r *MemoryRepository) List(_ context.Context, options ListOptions) (UserPage, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := make([]User, 0)
	for _, value := range r.users {
		if (options.AccountType != "" && value.AccountType != options.AccountType) || (options.Status != "" && value.Status != options.Status) {
			continue
		}
		items = append(items, value)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].UserID > items[j].UserID
		}
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	if options.Cursor != "" {
		cursor, err := decodeCursor(options.Cursor)
		if err != nil {
			return UserPage{}, err
		}
		filtered := items[:0]
		for _, item := range items {
			if item.CreatedAt.Before(cursor.CreatedAt) || (item.CreatedAt.Equal(cursor.CreatedAt) && item.UserID < cursor.UserID) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	limit := normalizeLimit(options.Limit)
	page := UserPage{}
	if len(items) > limit {
		page.NextCursor = encodeCursor(listCursor{CreatedAt: items[limit-1].CreatedAt, UserID: items[limit-1].UserID})
		items = items[:limit]
	}
	page.Items = items
	return page, nil
}

func (r *MemoryRepository) Update(_ context.Context, value User, expectedVersion int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := value.UserID
	old, ok := r.users[key]
	if !ok {
		return ErrUserNotFound
	}
	if old.Version != expectedVersion {
		return ErrVersionConflict
	}
	r.users[key] = value
	return nil
}

func (r *MemoryRepository) EnsureBuiltinRoles(_ context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, role := range BuiltinRoles(time.Now().UTC()) {
		if existing, exists := r.roles[role.RoleID]; exists {
			existing.Name, existing.Description, existing.Permissions, existing.Builtin = role.Name, role.Description, role.Permissions, true
			r.roles[role.RoleID] = existing
			continue
		}
		r.roles[role.RoleID] = role
	}
	return nil
}

func (r *MemoryRepository) CreateRole(_ context.Context, role Role) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := role.RoleID
	if _, exists := r.roles[key]; exists {
		return ErrRoleAlreadyExists
	}
	r.roles[key] = role
	return nil
}

func (r *MemoryRepository) ListRoles(_ context.Context) ([]Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := make([]Role, 0)
	for _, role := range r.roles {
		items = append(items, role)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}

func (r *MemoryRepository) GetRoles(_ context.Context, roleIDs []string) ([]Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := make([]Role, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		role, ok := r.roles[roleID]
		if !ok {
			return nil, ErrRoleNotFound
		}
		items = append(items, role)
	}
	return items, nil
}

func (r *MemoryRepository) CreateFriendship(_ context.Context, value Friend) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, _, key, err := CanonicalFriendUsers(value.UserA, value.UserB)
	if err != nil {
		return err
	}
	if _, exists := r.friends[key]; exists {
		return ErrFriendAlreadyExists
	}
	r.friends[key] = value
	return nil
}

func (r *MemoryRepository) ListFriendships(_ context.Context, userID string, limit int) ([]Friend, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := make([]Friend, 0)
	for _, value := range r.friends {
		if value.UserA == userID || value.UserB == userID {
			items = append(items, value)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.After(items[j].CreatedAt) })
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}

func (r *MemoryRepository) ListFriendshipsPage(_ context.Context, userID, next string, limit int) ([]Friend, string, error) {
	r.mu.RLock()
	items := make([]Friend, 0)
	for _, value := range r.friends {
		if value.UserA == userID || value.UserB == userID {
			items = append(items, value)
		}
	}
	r.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool {
		if items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].FriendshipID > items[j].FriendshipID
		}
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	if next != "" {
		cursor, err := decodeCursor(next)
		if err != nil {
			return nil, "", err
		}
		filtered := items[:0]
		for _, item := range items {
			if item.CreatedAt.Before(cursor.CreatedAt) || (item.CreatedAt.Equal(cursor.CreatedAt) && item.FriendshipID < cursor.UserID) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	limit = normalizeLimit(limit)
	nextCursor := ""
	if len(items) > limit {
		nextCursor = encodeCursor(listCursor{CreatedAt: items[limit-1].CreatedAt, UserID: items[limit-1].FriendshipID})
		items = items[:limit]
	}
	return items, nextCursor, nil
}

func (r *MemoryRepository) UpdateFriendRemark(_ context.Context, userID, friendUserID, remark string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, _, key, err := CanonicalFriendUsers(userID, friendUserID)
	if err != nil {
		return err
	}
	value, ok := r.friends[key]
	if !ok {
		return ErrUserNotFound
	}
	if userID == a {
		value.RemarkA = remark
	} else {
		value.RemarkB = remark
	}
	value.UpdatedAt = time.Now().UTC()
	r.friends[key] = value
	return nil
}

func (r *MemoryRepository) Ping(context.Context) error  { return nil }
func (r *MemoryRepository) Close(context.Context) error { return nil }

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return 50
	}
	if limit > 100 {
		return 100
	}
	return limit
}
