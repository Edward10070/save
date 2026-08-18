package user

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

func TestAuthTokenAndFriendLifecycle(t *testing.T) {
	repository := NewMemoryRepository()
	service := NewServiceWithFriends(repository, repository, bus.NoopPublisher{}, repository)

	alice, err := service.Register(t.Context(), "Alice", "alice-pass-123", "Alice")
	if err != nil {
		t.Fatalf("register alice: %v", err)
	}
	bob, err := service.Register(t.Context(), "Bob", "bob-pass-123", "Bob")
	if err != nil {
		t.Fatalf("register bob: %v", err)
	}
	result, err := service.Login(t.Context(), "alice", "alice-pass-123", "test-secret", time.Now().UTC())
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	claims, err := ParseAccessToken("test-secret", result.AccessToken, time.Now().UTC())
	if err != nil || claims.UserID != alice.UserID {
		t.Fatalf("token claims=%+v err=%v", claims, err)
	}
	if _, err := service.Login(t.Context(), "alice", "wrong-pass", "test-secret", time.Now().UTC()); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong password error=%v", err)
	}
	if _, err := service.AddFriend(t.Context(), alice.UserID, bob.UserID); err != nil {
		t.Fatalf("add friend: %v", err)
	}
	page, err := service.ListFriends(t.Context(), alice.UserID, 100)
	if err != nil || len(page.Items) != 1 || page.Items[0].User.UserID != bob.UserID {
		t.Fatalf("friends page=%+v err=%v", page, err)
	}
	if _, err := service.AddFriend(t.Context(), alice.UserID, bob.UserID); !errors.Is(err, ErrFriendAlreadyExists) {
		t.Fatalf("duplicate friendship error=%v", err)
	}
}

func TestHTTPRegisterLoginMeSearchAndFriends(t *testing.T) {
	repository := NewMemoryRepository()
	service := NewServiceWithFriends(repository, repository, bus.NoopPublisher{}, repository)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := httpapi.NewMuxWithOpenAPISpec("user-service", "test", logger, nil, nil, openAPISpec)
	NewHTTPHandler(service, "bootstrap", "test-secret").Register(mux)
	handler := httpapi.Handler(mux, logger)

	aliceResponse := doJSON(t, handler, http.MethodPost, "/api/v1/auth/register", "{\"username\":\"alice\",\"password\":\"alice-pass-123\",\"displayName\":\"Alice\"}", nil)
	if aliceResponse.Code != http.StatusCreated || !strings.Contains(aliceResponse.Body.String(), "\"accessToken\"") {
		t.Fatalf("register status=%d body=%s", aliceResponse.Code, aliceResponse.Body.String())
	}
	bobResponse := doJSON(t, handler, http.MethodPost, "/api/v1/auth/register", "{\"username\":\"bob\",\"password\":\"bob-pass-123\",\"displayName\":\"Bob\"}", nil)
	if bobResponse.Code != http.StatusCreated {
		t.Fatalf("register bob status=%d body=%s", bobResponse.Code, bobResponse.Body.String())
	}
	aliceAuth := decodeAuthResult(t, aliceResponse.Body.Bytes())
	bob := decodeAuthResult(t, bobResponse.Body.Bytes()).User
	headers := map[string]string{"X-Actor-User-ID": aliceAuth.User.UserID, "Authorization": "Bearer " + aliceAuth.AccessToken}

	me := doJSON(t, handler, http.MethodGet, "/api/v1/auth/me", "", headers)
	if me.Code != http.StatusOK || !strings.Contains(me.Body.String(), "\"username\":\"alice\"") {
		t.Fatalf("me status=%d body=%s", me.Code, me.Body.String())
	}
	search := doJSON(t, handler, http.MethodGet, "/api/v1/users/search?q=bob", "", headers)
	if search.Code != http.StatusOK || !strings.Contains(search.Body.String(), bob.UserID) {
		t.Fatalf("search status=%d body=%s", search.Code, search.Body.String())
	}
	add := doJSON(t, handler, http.MethodPost, "/api/v1/friends", "{\"friendUserId\":\""+bob.UserID+"\"}", headers)
	if add.Code != http.StatusCreated {
		t.Fatalf("add friend status=%d body=%s", add.Code, add.Body.String())
	}
	friends := doJSON(t, handler, http.MethodGet, "/api/v1/friends", "", headers)
	if friends.Code != http.StatusOK || !strings.Contains(friends.Body.String(), bob.UserID) {
		t.Fatalf("friends status=%d body=%s", friends.Code, friends.Body.String())
	}
	remark := doJSON(t, handler, http.MethodPatch, "/api/v1/contacts/"+bob.UserID, `{"remark":"Risk contact"}`, headers)
	if remark.Code != http.StatusOK {
		t.Fatalf("contact remark status=%d body=%s", remark.Code, remark.Body.String())
	}
	contacts := doJSON(t, handler, http.MethodGet, "/api/v1/contacts", "", headers)
	if contacts.Code != http.StatusOK || !strings.Contains(contacts.Body.String(), "Risk contact") {
		t.Fatalf("contacts status=%d body=%s", contacts.Code, contacts.Body.String())
	}
	invalid := doJSON(t, handler, http.MethodGet, "/api/v1/auth/me", "", map[string]string{"Authorization": "Bearer invalid"})
	if invalid.Code != http.StatusUnauthorized {
		t.Fatalf("invalid token status=%d body=%s", invalid.Code, invalid.Body.String())
	}
}

func decodeAuthResult(t *testing.T, data []byte) AuthResult {
	t.Helper()
	var result AuthResult
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("decode auth: %v body=%s", err, data)
	}
	return result
}
