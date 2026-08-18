package user

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

type HTTPHandler struct {
	service        *Service
	bootstrapToken string
	authSecret     string
}

func NewHTTPHandler(service *Service, bootstrapToken string, authSecrets ...string) *HTTPHandler {
	secret := "riskmesh-local-auth-secret"
	if len(authSecrets) > 0 && strings.TrimSpace(authSecrets[0]) != "" {
		secret = strings.TrimSpace(authSecrets[0])
	}
	return &HTTPHandler{service: service, bootstrapToken: bootstrapToken, authSecret: secret}
}

func (h *HTTPHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/register", h.register)
	mux.HandleFunc("POST /api/v1/auth/login", h.login)
	mux.HandleFunc("GET /api/v1/auth/me", h.me)
	mux.HandleFunc("GET /api/v1/users", h.listUsers)
	mux.HandleFunc("GET /api/v1/users/search", h.searchUsers)
	mux.HandleFunc("POST /api/v1/users", h.createUser)
	mux.HandleFunc("GET /api/v1/users/{userId}", h.getUser)
	mux.HandleFunc("PATCH /api/v1/users/{userId}", h.updateUser)
	mux.HandleFunc("POST /api/v1/users/{userId}/disable", h.disableUser)
	mux.HandleFunc("GET /api/v1/users/{userId}/permissions", h.getPermissions)
	mux.HandleFunc("POST /api/v1/users/{userId}/can-message", h.canMessage)
	mux.HandleFunc("GET /api/v1/roles", h.listRoles)
	mux.HandleFunc("POST /api/v1/roles", h.createRole)
	mux.HandleFunc("GET /api/v1/friends", h.listFriends)
	mux.HandleFunc("POST /api/v1/friends", h.addFriend)
	mux.HandleFunc("GET /api/v1/contacts", h.listFriends)
	mux.HandleFunc("POST /api/v1/contacts", h.addFriend)
	mux.HandleFunc("PATCH /api/v1/contacts/{friendUserId}", h.updateContact)
}

type registerRequest struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"displayName"`
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type addFriendRequest struct {
	FriendUserID string `json:"friendUserId"`
}

type updateContactRequest struct {
	Remark string `json:"remark"`
}

type createUserRequest struct {
	Username      string       `json:"username"`
	Email         string       `json:"email"`
	DisplayName   string       `json:"displayName"`
	AccountType   AccountType  `json:"accountType"`
	RoleIDs       []string     `json:"roleIds"`
	Permissions   []Permission `json:"permissions"`
	Password      string       `json:"password"`
	SourceService string       `json:"sourceService"`
}

type updateUserRequest struct {
	Email       *string       `json:"email"`
	DisplayName *string       `json:"displayName"`
	Status      *Status       `json:"status"`
	RoleIDs     *[]string     `json:"roleIds"`
	Permissions *[]Permission `json:"permissions"`
	Password    *string       `json:"password"`
}

type createRoleRequest struct {
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Permissions []Permission `json:"permissions"`
}

type canMessageRequest struct {
	RecipientUserID string `json:"recipientUserId"`
}

func (h *HTTPHandler) register(w http.ResponseWriter, r *http.Request) {
	var request registerRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	_, err := h.service.Register(r.Context(), request.Username, request.Password, request.DisplayName)
	if err != nil {
		h.writeError(w, err)
		return
	}
	result, err := h.service.Login(r.Context(), request.Username, request.Password, h.authSecret, time.Now().UTC())
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusCreated, result)
}

func (h *HTTPHandler) login(w http.ResponseWriter, r *http.Request) {
	var request loginRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	result, err := h.service.Login(r.Context(), request.Username, request.Password, h.authSecret, time.Now().UTC())
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, result)
}

func (h *HTTPHandler) me(w http.ResponseWriter, r *http.Request) {
	actorID, ok := h.authenticatedIdentity(w, r)
	if !ok {
		return
	}
	value, err := h.service.Get(r.Context(), actorID)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, value)
}

func (h *HTTPHandler) listUsers(w http.ResponseWriter, r *http.Request) {
	if !h.requirePermission(w, r, PermissionUserRead) {
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, err := h.service.List(r.Context(), ListOptions{AccountType: AccountType(strings.ToUpper(r.URL.Query().Get("accountType"))), Status: Status(strings.ToUpper(r.URL.Query().Get("status"))), Limit: limit, Cursor: r.URL.Query().Get("cursor")})
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, page)
}

func (h *HTTPHandler) createUser(w http.ResponseWriter, r *http.Request) {
	var request createUserRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	bootstrap := h.bootstrapToken != "" && request.AccountType == AccountAdmin && r.Header.Get("X-Bootstrap-Token") == h.bootstrapToken
	if !bootstrap && !h.requirePermission(w, r, PermissionUserManage) {
		return
	}
	value, err := h.service.Create(r.Context(), CreateUserInput{Username: request.Username, Email: request.Email, DisplayName: request.DisplayName, AccountType: request.AccountType, RoleIDs: request.RoleIDs, Permissions: request.Permissions, Password: request.Password, SourceService: request.SourceService})
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusCreated, value)
}

func (h *HTTPHandler) getUser(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	if !h.requireSelfOrPermission(w, r, userID, PermissionUserRead, PermissionUserReadSelf) {
		return
	}
	value, err := h.service.Get(r.Context(), userID)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, value)
}

func (h *HTTPHandler) updateUser(w http.ResponseWriter, r *http.Request) {
	if !h.requirePermission(w, r, PermissionUserManage) {
		return
	}
	var request updateUserRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	value, err := h.service.Update(r.Context(), UpdateUserInput{UserID: r.PathValue("userId"), Email: request.Email, DisplayName: request.DisplayName, Status: request.Status, RoleIDs: request.RoleIDs, Permissions: request.Permissions, Password: request.Password})
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, value)
}

func (h *HTTPHandler) disableUser(w http.ResponseWriter, r *http.Request) {
	if !h.requirePermission(w, r, PermissionUserManage) {
		return
	}
	value, err := h.service.Disable(r.Context(), r.PathValue("userId"))
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, value)
}

func (h *HTTPHandler) getPermissions(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	if !h.requireSelfOrPermission(w, r, userID, PermissionUserRead, PermissionUserReadSelf) {
		return
	}
	value, err := h.service.Get(r.Context(), userID)
	if err != nil {
		h.writeError(w, err)
		return
	}
	permissions, err := h.effectivePermissions(r.Context(), value)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{"userId": userID, "accountType": value.AccountType, "permissions": permissions})
}

func (h *HTTPHandler) canMessage(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	if r.Header.Get("X-Actor-User-ID") != userID {
		httpapi.JSONError(w, http.StatusForbidden, "permission_denied", ErrPermissionDenied.Error())
		return
	}
	var request canMessageRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	allowed, err := h.service.CanMessage(r.Context(), userID, request.RecipientUserID)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{"allowed": allowed, "senderUserId": userID, "recipientUserId": request.RecipientUserID})
}

func (h *HTTPHandler) searchUsers(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authenticatedIdentity(w, r); !ok {
		return
	}
	page, err := h.service.SearchUsers(r.Context(), r.URL.Query().Get("q"), mustLimit(r.URL.Query().Get("limit")))
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, page)
}

func (h *HTTPHandler) listFriends(w http.ResponseWriter, r *http.Request) {
	actorID, ok := h.authenticatedIdentity(w, r)
	if !ok {
		return
	}
	page, err := h.service.ListFriendsPage(r.Context(), actorID, r.URL.Query().Get("cursor"), mustLimit(r.URL.Query().Get("limit")))
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, page)
}

func (h *HTTPHandler) addFriend(w http.ResponseWriter, r *http.Request) {
	actorID, ok := h.authenticatedIdentity(w, r)
	if !ok {
		return
	}
	var request addFriendRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	value, err := h.service.AddFriend(r.Context(), actorID, request.FriendUserID)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusCreated, map[string]any{"user": value})
}

func (h *HTTPHandler) updateContact(w http.ResponseWriter, r *http.Request) {
	actorID, ok := h.authenticatedIdentity(w, r)
	if !ok {
		return
	}
	var request updateContactRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	if err := h.service.UpdateFriendRemark(r.Context(), actorID, r.PathValue("friendUserId"), request.Remark); err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{"friendUserId": r.PathValue("friendUserId"), "remark": strings.TrimSpace(request.Remark)})
}

func (h *HTTPHandler) listRoles(w http.ResponseWriter, r *http.Request) {
	if !h.requirePermission(w, r, PermissionUserRead) {
		return
	}
	roles, err := h.service.ListRoles(r.Context())
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{"items": roles})
}

func (h *HTTPHandler) createRole(w http.ResponseWriter, r *http.Request) {
	if !h.requirePermission(w, r, PermissionRoleManage) {
		return
	}
	var request createRoleRequest
	if !decodeJSON(w, r, &request) {
		return
	}
	role, err := h.service.CreateRole(r.Context(), CreateRoleInput{Name: request.Name, Description: request.Description, Permissions: request.Permissions})
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusCreated, role)
}

func (h *HTTPHandler) effectivePermissions(ctx context.Context, value User) ([]Permission, error) {
	if value.AccountType == AccountAdmin {
		return append([]Permission(nil), allAdminPermissions...), nil
	}
	roleIDs := value.RoleIDs
	if len(roleIDs) == 0 {
		roleIDs = []string{DefaultRoleID(value.AccountType)}
	}
	roles, err := h.service.roles.GetRoles(ctx, roleIDs)
	if err != nil {
		return nil, err
	}
	seen := make(map[Permission]struct{})
	permissions := make([]Permission, 0)
	for _, role := range roles {
		for _, permission := range role.Permissions {
			if _, ok := seen[permission]; !ok {
				seen[permission] = struct{}{}
				permissions = append(permissions, permission)
			}
		}
	}
	for _, permission := range value.PermissionGrants {
		if _, ok := seen[permission]; !ok {
			seen[permission] = struct{}{}
			permissions = append(permissions, permission)
		}
	}
	return permissions, nil
}

func (h *HTTPHandler) requireSelfOrPermission(w http.ResponseWriter, r *http.Request, userID string, permissions ...Permission) bool {
	actorID, identityErr := h.identity(r)
	if identityErr != nil {
		h.writeError(w, identityErr)
		return false
	}
	if actorID == userID {
		allowed, err := h.service.CheckPermission(r.Context(), actorID, PermissionUserReadSelf)
		if err == nil && allowed {
			return true
		}
	}
	for _, permission := range permissions {
		if h.checkPermission(w, r, permission) {
			return true
		}
	}
	return false
}

func (h *HTTPHandler) requirePermission(w http.ResponseWriter, r *http.Request, permission Permission) bool {
	return h.checkPermission(w, r, permission)
}

func (h *HTTPHandler) checkPermission(w http.ResponseWriter, r *http.Request, permission Permission) bool {
	actorID, identityErr := h.identity(r)
	if identityErr != nil {
		h.writeError(w, identityErr)
		return false
	}
	if actorID == "" {
		httpapi.JSONError(w, http.StatusUnauthorized, "actor_required", "X-Actor-User-ID is required")
		return false
	}
	allowed, err := h.service.CheckPermission(r.Context(), actorID, permission)
	if err != nil {
		h.writeError(w, err)
		return false
	}
	if !allowed {
		httpapi.JSONError(w, http.StatusForbidden, "permission_denied", ErrPermissionDenied.Error())
		return false
	}
	return true
}

func (h *HTTPHandler) writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, ErrUserNotFound), errors.Is(err, ErrRoleNotFound):
		status = http.StatusNotFound
	case errors.Is(err, ErrUserAlreadyExists), errors.Is(err, ErrRoleAlreadyExists):
		status = http.StatusConflict
	case errors.Is(err, ErrFriendAlreadyExists):
		status = http.StatusConflict
	case errors.Is(err, ErrInvalidUser), errors.Is(err, ErrInvalidRole), errors.Is(err, ErrVersionConflict), errors.Is(err, ErrCannotAddSelf):
		status = http.StatusBadRequest
	case errors.Is(err, ErrInvalidCredentials), errors.Is(err, ErrInvalidToken):
		status = http.StatusUnauthorized
	case errors.Is(err, ErrPermissionDenied), errors.Is(err, ErrUserDisabled):
		status = http.StatusForbidden
	}
	httpapi.JSONError(w, status, "user_service_error", err.Error())
}

func (h *HTTPHandler) authenticatedIdentity(w http.ResponseWriter, r *http.Request) (string, bool) {
	actorID, err := h.identity(r)
	if err != nil || actorID == "" {
		if err == nil {
			err = ErrInvalidToken
		}
		h.writeError(w, err)
		return "", false
	}
	if strings.TrimSpace(r.Header.Get("Authorization")) == "" {
		h.writeError(w, ErrInvalidToken)
		return "", false
	}
	return actorID, true
}

func (h *HTTPHandler) identity(r *http.Request) (string, error) {
	headerActor := strings.TrimSpace(r.Header.Get("X-Actor-User-ID"))
	authorization := strings.TrimSpace(r.Header.Get("Authorization"))
	if authorization == "" {
		return headerActor, nil
	}
	parts := strings.Fields(authorization)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", ErrInvalidToken
	}
	claims, err := ParseAccessToken(h.authSecret, parts[1], time.Now().UTC())
	if err != nil {
		return "", err
	}
	if headerActor != "" && headerActor != claims.UserID {
		return "", ErrInvalidToken
	}
	return claims.UserID, nil
}

func mustLimit(value string) int {
	limit, _ := strconv.Atoi(value)
	return limit
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		httpapi.JSONError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return false
	}
	return true
}
