package user

import (
	"context"
	"errors"
	"strings"
	"time"
)

type AccountType string

const (
	AccountAdmin    AccountType = "ADMIN"
	AccountNormal   AccountType = "NORMAL"
	AccountInternal AccountType = "INTERNAL"
	AccountSystem   AccountType = "SYSTEM"
)

type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusDisabled Status = "DISABLED"
	StatusInvited  Status = "INVITED"
)

type Permission string

const (
	PermissionUserRead         Permission = "user:read"
	PermissionUserReadSelf     Permission = "user:self:read"
	PermissionUserManage       Permission = "user:manage"
	PermissionRoleManage       Permission = "role:manage"
	PermissionIMSingleRead     Permission = "im:single:read"
	PermissionIMSingleSend     Permission = "im:single:send"
	PermissionIMSingleModerate Permission = "im:single:moderate"
	PermissionIMGroupRead      Permission = "im:group:read"
	PermissionIMGroupSend      Permission = "im:group:send"
	PermissionIMGroupManage    Permission = "im:group:manage"
	PermissionSystemNoticeRead Permission = "system_notice:read"
	PermissionSystemNoticeSend Permission = "system_notice:send"
	PermissionEventPublish     Permission = "event:publish"
)

var allAdminPermissions = []Permission{
	PermissionUserRead, PermissionUserReadSelf, PermissionUserManage, PermissionRoleManage,
	PermissionIMSingleRead, PermissionIMSingleSend, PermissionIMSingleModerate,
	PermissionIMGroupRead, PermissionIMGroupSend, PermissionIMGroupManage,
	PermissionSystemNoticeRead, PermissionSystemNoticeSend, PermissionEventPublish,
}

type User struct {
	UserID             string       `json:"userId" bson:"userId"`
	Username           string       `json:"username" bson:"username"`
	Email              string       `json:"email,omitempty" bson:"email,omitempty"`
	DisplayName        string       `json:"displayName" bson:"displayName"`
	AccountType        AccountType  `json:"accountType" bson:"accountType"`
	Status             Status       `json:"status" bson:"status"`
	RoleIDs            []string     `json:"roleIds" bson:"roleIds"`
	PermissionGrants   []Permission `json:"permissionGrants,omitempty" bson:"permissionGrants,omitempty"`
	SourceService      string       `json:"sourceService,omitempty" bson:"sourceService,omitempty"`
	PasswordConfigured bool         `json:"passwordConfigured" bson:"-"`
	PasswordHash       string       `json:"-" bson:"passwordHash,omitempty"`
	Version            int64        `json:"version" bson:"version"`
	CreatedAt          time.Time    `json:"createdAt" bson:"createdAt"`
	UpdatedAt          time.Time    `json:"updatedAt" bson:"updatedAt"`
}

type Role struct {
	RoleID      string       `json:"roleId" bson:"roleId"`
	Name        string       `json:"name" bson:"name"`
	Description string       `json:"description,omitempty" bson:"description,omitempty"`
	Permissions []Permission `json:"permissions" bson:"permissions"`
	Builtin     bool         `json:"builtin" bson:"builtin"`
	Version     int64        `json:"version" bson:"version"`
	CreatedAt   time.Time    `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time    `json:"updatedAt" bson:"updatedAt"`
}

type CreateUserInput struct {
	Username      string
	Email         string
	DisplayName   string
	AccountType   AccountType
	RoleIDs       []string
	Permissions   []Permission
	Password      string
	SourceService string
}

type UpdateUserInput struct {
	UserID      string
	Email       *string
	DisplayName *string
	Status      *Status
	RoleIDs     *[]string
	Permissions *[]Permission
	Password    *string
}

type CreateRoleInput struct {
	Name        string
	Description string
	Permissions []Permission
}

type ListOptions struct {
	AccountType AccountType
	Status      Status
	Limit       int
	Cursor      string
}

type UserPage struct {
	Items      []User `json:"items"`
	NextCursor string `json:"nextCursor,omitempty"`
}

type Friend struct {
	FriendshipID string    `json:"friendshipId" bson:"friendshipId"`
	UserA        string    `json:"userA" bson:"userA"`
	UserB        string    `json:"userB" bson:"userB"`
	RemarkA      string    `json:"remarkA,omitempty" bson:"remarkA,omitempty"`
	RemarkB      string    `json:"remarkB,omitempty" bson:"remarkB,omitempty"`
	CreatedAt    time.Time `json:"createdAt" bson:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt" bson:"updatedAt"`
}

type FriendItem struct {
	User    User      `json:"user"`
	AddedAt time.Time `json:"addedAt"`
	Remark  string    `json:"remark,omitempty"`
}

type FriendPage struct {
	Items      []FriendItem `json:"items"`
	NextCursor string       `json:"nextCursor,omitempty"`
}

type AuthResult struct {
	AccessToken string    `json:"accessToken"`
	TokenType   string    `json:"tokenType"`
	ExpiresAt   time.Time `json:"expiresAt"`
	User        User      `json:"user"`
}

type UserRepository interface {
	Create(context.Context, User) error
	Get(context.Context, string) (User, error)
	GetByUsername(context.Context, string) (User, error)
	List(context.Context, ListOptions) (UserPage, error)
	Update(context.Context, User, int64) error
	Ping(context.Context) error
	Close(context.Context) error
}

type FriendRepository interface {
	CreateFriendship(context.Context, Friend) error
	ListFriendships(context.Context, string, int) ([]Friend, error)
	UpdateFriendRemark(context.Context, string, string, string) error
}

type FriendPageRepository interface {
	ListFriendshipsPage(context.Context, string, string, int) ([]Friend, string, error)
}

type RoleRepository interface {
	EnsureBuiltinRoles(context.Context) error
	CreateRole(context.Context, Role) error
	ListRoles(context.Context) ([]Role, error)
	GetRoles(context.Context, []string) ([]Role, error)
	Ping(context.Context) error
}

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrRoleNotFound        = errors.New("role not found")
	ErrUserAlreadyExists   = errors.New("user already exists")
	ErrRoleAlreadyExists   = errors.New("role already exists")
	ErrVersionConflict     = errors.New("user version conflict")
	ErrInvalidUser         = errors.New("invalid user")
	ErrInvalidRole         = errors.New("invalid role")
	ErrPermissionDenied    = errors.New("permission denied")
	ErrUserDisabled        = errors.New("user is disabled")
	ErrInvalidCredentials  = errors.New("invalid username or password")
	ErrInvalidToken        = errors.New("invalid access token")
	ErrFriendAlreadyExists = errors.New("friendship already exists")
	ErrCannotAddSelf       = errors.New("cannot add yourself as a friend")
)

func (u User) Validate() error {
	u.Username = strings.TrimSpace(u.Username)
	if u.UserID == "" || u.Username == "" || !validAccountType(u.AccountType) || !validStatus(u.Status) {
		return ErrInvalidUser
	}
	return nil
}

func (r Role) Validate() error {
	if r.RoleID == "" || strings.TrimSpace(r.Name) == "" || r.Version < 1 {
		return ErrInvalidRole
	}
	return nil
}

func validAccountType(value AccountType) bool {
	return value == AccountAdmin || value == AccountNormal || value == AccountInternal || value == AccountSystem
}

func validStatus(value Status) bool {
	return value == StatusActive || value == StatusDisabled || value == StatusInvited
}

func CanonicalFriendUsers(userA, userB string) (string, string, string, error) {
	userA = strings.TrimSpace(userA)
	userB = strings.TrimSpace(userB)
	if userA == "" || userB == "" || userA == userB {
		return "", "", "", ErrCannotAddSelf
	}
	if userA > userB {
		userA, userB = userB, userA
	}
	return userA, userB, userA + ":" + userB, nil
}

func DefaultRoleID(accountType AccountType) string {
	switch accountType {
	case AccountAdmin:
		return "builtin_admin"
	case AccountInternal:
		return "builtin_internal"
	case AccountSystem:
		return "builtin_system"
	default:
		return "builtin_normal"
	}
}

func BuiltinRoles(now time.Time) []Role {
	return []Role{
		{RoleID: "builtin_admin", Name: "Administrator", Description: "Full system administration", Permissions: append([]Permission(nil), allAdminPermissions...), Builtin: true, Version: 1, CreatedAt: now, UpdatedAt: now},
		{RoleID: "builtin_normal", Name: "Normal User", Description: "Normal user", Permissions: []Permission{PermissionUserReadSelf, PermissionIMSingleRead, PermissionIMSingleSend, PermissionIMGroupRead, PermissionIMGroupSend, PermissionSystemNoticeRead}, Builtin: true, Version: 1, CreatedAt: now, UpdatedAt: now},
		{RoleID: "builtin_internal", Name: "Internal User", Description: "Internal operations user", Permissions: []Permission{PermissionUserRead, PermissionIMSingleRead, PermissionIMSingleSend, PermissionIMSingleModerate, PermissionIMGroupRead, PermissionIMGroupSend, PermissionIMGroupManage, PermissionSystemNoticeRead}, Builtin: true, Version: 1, CreatedAt: now, UpdatedAt: now},
		{RoleID: "builtin_system", Name: "System Account", Description: "System event notification account", Permissions: []Permission{PermissionUserRead, PermissionIMSingleSend, PermissionSystemNoticeSend, PermissionEventPublish}, Builtin: true, Version: 1, CreatedAt: now, UpdatedAt: now},
	}
}
