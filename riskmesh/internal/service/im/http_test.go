package im

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

func TestHTTPConversationMessageAndSwagger(t *testing.T) {
	directory := newFakeDirectory(fakeUser("usr_alice", "NORMAL"), fakeUser("usr_bob", "NORMAL"))
	service := NewService(NewMemoryRepository(), directory, bus.NoopPublisher{}, nil)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := httpapi.NewMuxWithOpenAPISpec("im-service", "test", logger, nil, nil, OpenAPISpec())
	NewHTTPHandler(service).Register(mux)
	handler := httpapi.Handler(mux, logger)
	headers := map[string]string{"X-Actor-User-ID": "usr_alice"}
	conversationResponse := doIMJSON(t, handler, http.MethodPost, "/api/v1/im/conversations", `{"recipientUserId":"usr_bob"}`, headers)
	if conversationResponse.Code != http.StatusOK {
		t.Fatalf("conversation status=%d body=%s", conversationResponse.Code, conversationResponse.Body.String())
	}
	var conversation Conversation
	if err := json.Unmarshal(conversationResponse.Body.Bytes(), &conversation); err != nil {
		t.Fatal(err)
	}
	bootstrap := doIMJSON(t, handler, http.MethodGet, "/api/v1/im/conversations/updates?limit=1", "", headers)
	if bootstrap.Code != http.StatusOK {
		t.Fatalf("sync bootstrap status=%d body=%s", bootstrap.Code, bootstrap.Body.String())
	}
	var syncCursor ConversationUpdatePage
	if err := json.Unmarshal(bootstrap.Body.Bytes(), &syncCursor); err != nil || syncCursor.NextCursor == "" {
		t.Fatalf("sync bootstrap page=%+v err=%v", syncCursor, err)
	}
	messageResponse := doIMJSON(t, handler, http.MethodPost, "/api/v1/im/conversations/"+conversation.ConversationID+"/messages", `{"clientMessageId":"web-1","body":"hello from http"}`, headers)
	if messageResponse.Code != http.StatusCreated {
		t.Fatalf("message status=%d body=%s", messageResponse.Code, messageResponse.Body.String())
	}
	updates := doIMJSON(t, handler, http.MethodGet, "/api/v1/im/conversations/updates?limit=10&cursor="+syncCursor.NextCursor, "", headers)
	if updates.Code != http.StatusOK {
		t.Fatalf("sync updates status=%d body=%s", updates.Code, updates.Body.String())
	}
	var updatePage ConversationUpdatePage
	if err := json.Unmarshal(updates.Body.Bytes(), &updatePage); err != nil || len(updatePage.Items) != 1 || updatePage.Items[0].LastMessageSeq != 1 {
		t.Fatalf("sync updates page=%+v err=%v", updatePage, err)
	}
	history := doIMJSON(t, handler, http.MethodGet, "/api/v1/im/conversations/"+conversation.ConversationID+"/messages", "", headers)
	if history.Code != http.StatusOK || !strings.Contains(history.Body.String(), "hello from http") {
		t.Fatalf("history status=%d body=%s", history.Code, history.Body.String())
	}
	var historyPage MessagePage
	if err := json.Unmarshal(history.Body.Bytes(), &historyPage); err != nil || len(historyPage.Items) != 1 {
		t.Fatalf("history page=%+v err=%v", historyPage, err)
	}
	media := doIMJSON(t, handler, http.MethodPost, "/api/v1/im/conversations/"+conversation.ConversationID+"/messages", `{"type":"IMAGE","content":{"url":"https://cdn.example/image.webp","width":64,"height":64},"mentions":[{"userId":"usr_bob","start":0,"length":4}]}`, headers)
	if media.Code != http.StatusCreated || !strings.Contains(media.Body.String(), `"type":"IMAGE"`) || !strings.Contains(media.Body.String(), "image.webp") {
		t.Fatalf("media status=%d body=%s", media.Code, media.Body.String())
	}
	read := doIMJSON(t, handler, http.MethodPost, "/api/v1/im/conversations/"+conversation.ConversationID+"/read", `{"sequence":2}`, headers)
	if read.Code != http.StatusOK || !strings.Contains(read.Body.String(), `"lastReadSeq":2`) {
		t.Fatalf("read status=%d body=%s", read.Code, read.Body.String())
	}
	readCursor := doIMJSON(t, handler, http.MethodGet, "/api/v1/im/conversations/"+conversation.ConversationID+"/read", "", headers)
	if readCursor.Code != http.StatusOK || !strings.Contains(readCursor.Body.String(), `"lastReadSeq":2`) {
		t.Fatalf("read cursor status=%d body=%s", readCursor.Code, readCursor.Body.String())
	}
	retract := doIMJSON(t, handler, http.MethodPost, "/api/v1/im/conversations/"+conversation.ConversationID+"/messages/"+historyPage.Items[0].MessageID+"/retract", "", headers)
	if retract.Code != http.StatusOK || !strings.Contains(retract.Body.String(), `"status":"RETRACTED"`) || strings.Contains(retract.Body.String(), "hello from http") {
		t.Fatalf("retract status=%d body=%s", retract.Code, retract.Body.String())
	}
	unauthorized := doIMJSON(t, handler, http.MethodGet, "/api/v1/im/conversations", "", nil)
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status=%d body=%s", unauthorized.Code, unauthorized.Body.String())
	}
	spec := doIMJSON(t, handler, http.MethodGet, "/openapi.yaml", "", nil)
	if spec.Code != http.StatusOK || !strings.Contains(spec.Body.String(), "RiskMesh IM Service API") || !strings.Contains(spec.Body.String(), "FRIEND_REQUEST") || !strings.Contains(spec.Body.String(), "MessageContent") {
		t.Fatalf("swagger status=%d body=%s", spec.Code, spec.Body.String())
	}
	for _, testCase := range qualityNormalMessageCases() {
		if !strings.Contains(spec.Body.String(), string(testCase.typeValue)) {
			t.Fatalf("swagger is missing normal message type %s", testCase.typeValue)
		}
	}
	for _, typeValue := range qualityNotificationTypes() {
		if !strings.Contains(spec.Body.String(), string(typeValue)) {
			t.Fatalf("swagger is missing notification type %s", typeValue)
		}
	}
}

func doIMJSON(t *testing.T, handler http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
