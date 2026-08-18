package im

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/riskmesh/riskmesh/pkg/bus"
)

func TestHTTPReadCursorSystemNoticeAndValidationErrors(t *testing.T) {
	directory := newFakeDirectory(fakeUser("usr_alice", "NORMAL"), fakeUser("usr_bob", "NORMAL"), fakeUser("usr_system", "SYSTEM"))
	service := NewService(NewMemoryRepository(), directory, nil, nil)
	mux := http.NewServeMux()
	NewHTTPHandler(service).Register(mux)
	headers := map[string]string{"X-Actor-User-ID": "usr_alice"}
	conversationResponse := doIMJSON(t, mux, http.MethodPost, "/api/v1/im/conversations", `{"recipientUserId":"usr_bob"}`, headers)
	if conversationResponse.Code != http.StatusOK {
		t.Fatalf("conversation status=%d body=%s", conversationResponse.Code, conversationResponse.Body.String())
	}
	var conversation Conversation
	if err := json.Unmarshal(conversationResponse.Body.Bytes(), &conversation); err != nil {
		t.Fatal(err)
	}
	messagePath := "/api/v1/im/conversations/" + conversation.ConversationID + "/messages"
	sent := doIMJSON(t, mux, http.MethodPost, messagePath, `{"body":"hello"}`, headers)
	if sent.Code != http.StatusCreated {
		t.Fatalf("message status=%d body=%s", sent.Code, sent.Body.String())
	}
	readPath := "/api/v1/im/conversations/" + conversation.ConversationID + "/read"
	marked := doIMJSON(t, mux, http.MethodPost, readPath, `{"sequence":99}`, headers)
	if marked.Code != http.StatusOK || !strings.Contains(marked.Body.String(), `"lastReadSeq":1`) {
		t.Fatalf("mark read status=%d body=%s", marked.Code, marked.Body.String())
	}
	read := doIMJSON(t, mux, http.MethodGet, readPath, "", headers)
	if read.Code != http.StatusOK || !strings.Contains(read.Body.String(), `"lastReadSeq":1`) {
		t.Fatalf("get read status=%d body=%s", read.Code, read.Body.String())
	}
	notice := doIMJSON(t, mux, http.MethodPost, "/api/v1/im/system-notices", `{"recipientUserId":"usr_alice","body":"risk notice"}`, map[string]string{"X-Actor-User-ID": "usr_system"})
	if notice.Code != http.StatusCreated || !strings.Contains(notice.Body.String(), "SYSTEM_NOTICE") {
		t.Fatalf("notice status=%d body=%s", notice.Code, notice.Body.String())
	}
	invalidQuery := doIMJSON(t, mux, http.MethodGet, "/api/v1/im/conversations?limit=no", "", headers)
	if invalidQuery.Code != http.StatusBadRequest || !strings.Contains(invalidQuery.Body.String(), "im_service_error") {
		t.Fatalf("invalid query status=%d body=%s", invalidQuery.Code, invalidQuery.Body.String())
	}
	invalidJSON := doIMJSON(t, mux, http.MethodPost, "/api/v1/im/conversations", "{", headers)
	if invalidJSON.Code != http.StatusBadRequest || !strings.Contains(invalidJSON.Body.String(), "invalid_json") {
		t.Fatalf("invalid JSON status=%d body=%s", invalidJSON.Code, invalidJSON.Body.String())
	}
	unauthorized := doIMJSON(t, mux, http.MethodGet, "/api/v1/im/conversations", "", nil)
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status=%d body=%s", unauthorized.Code, unauthorized.Body.String())
	}
}

func TestHTTPGroupManagementAndMessages(t *testing.T) {
	directory := newFakeDirectory(fakeUser("usr_alice", "NORMAL"), fakeUser("usr_bob", "NORMAL"))
	service := NewService(NewMemoryRepository(), directory, bus.NoopPublisher{}, nil)
	mux := http.NewServeMux()
	NewHTTPHandler(service).Register(mux)
	headers := map[string]string{"X-Actor-User-ID": "usr_alice"}
	created := doIMJSON(t, mux, http.MethodPost, "/api/v1/im/groups", `{"name":"Risk Team","memberIds":["usr_bob"]}`, headers)
	if created.Code != http.StatusCreated || !strings.Contains(created.Body.String(), "Risk Team") {
		t.Fatalf("create group status=%d body=%s", created.Code, created.Body.String())
	}
	var detail GroupDetail
	if err := json.Unmarshal(created.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	groups := doIMJSON(t, mux, http.MethodGet, "/api/v1/im/groups", "", headers)
	if groups.Code != http.StatusOK || !strings.Contains(groups.Body.String(), detail.Group.GroupID) {
		t.Fatalf("groups status=%d body=%s", groups.Code, groups.Body.String())
	}
	conversation := doIMJSON(t, mux, http.MethodPost, "/api/v1/im/groups/"+detail.Group.GroupID+"/conversation", "", headers)
	if conversation.Code != http.StatusOK || !strings.Contains(conversation.Body.String(), `"kind":"GROUP"`) {
		t.Fatalf("conversation status=%d body=%s", conversation.Code, conversation.Body.String())
	}
	var value Conversation
	if err := json.Unmarshal(conversation.Body.Bytes(), &value); err != nil {
		t.Fatal(err)
	}
	message := doIMJSON(t, mux, http.MethodPost, "/api/v1/im/conversations/"+value.ConversationID+"/messages", `{"body":"group hello"}`, headers)
	if message.Code != http.StatusCreated || !strings.Contains(message.Body.String(), "group hello") {
		t.Fatalf("message status=%d body=%s", message.Code, message.Body.String())
	}
}
