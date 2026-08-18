package im

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// TestRealIMWebSocketKafkaMongoChain exercises the deployed local stack:
// user-service creates A/B, A sends through im-gateway, Kafka delivers the
// command/event, B advances the read cursor, and MongoDB is checked directly.
// It is opt-in because ordinary unit tests must not require Docker services.
func TestRealIMWebSocketKafkaMongoChain(t *testing.T) {
	if os.Getenv("RISK_MESH_IM_E2E") != "1" {
		t.Skip("set RISK_MESH_IM_E2E=1 to run the Docker-backed IM E2E test")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	suffix := strings.ReplaceAll(uuid.NewString(), "-", "")
	userBase := e2eEnv("RISK_MESH_USER_HTTP", "http://127.0.0.1:8085")
	gatewayBase := e2eEnv("RISK_MESH_GATEWAY_HTTP", "http://127.0.0.1:8083")
	imBase := e2eEnv("RISK_MESH_HTTP", "http://127.0.0.1:8086")
	bootstrapToken := e2eEnv("RISK_MESH_USER_BOOTSTRAP_TOKEN", "riskmesh-local-bootstrap")

	adminID := createE2EUser(t, userBase, "", bootstrapToken, "admin-"+suffix, "ADMIN")
	aliceID := createE2EUser(t, userBase, adminID, "", "alice-"+suffix, "NORMAL")
	bobID := createE2EUser(t, userBase, adminID, "", "bob-"+suffix, "NORMAL")

	alice := dialE2EWebSocket(t, gatewayBase, aliceID, bobID)
	defer alice.Close()
	bob := dialE2EWebSocket(t, gatewayBase, bobID, aliceID)
	defer bob.Close()
	readE2EFrame(t, alice, WebSocketFrameHistory)
	readE2EFrame(t, bob, WebSocketFrameHistory)

	clientMessageID := "e2e-client-" + suffix
	if err := alice.WriteJSON(message{Type: string(MessageText), ClientMessageID: clientMessageID, Payload: gatewayJSON(map[string]string{"body": "hello from alice"})}); err != nil {
		t.Fatalf("A send: %v", err)
	}
	aliceMessage := readE2EMessageAfterAccepted(t, alice)
	bobMessage := readE2EMessage(t, bob)
	if aliceMessage.MessageID == "" || aliceMessage.MessageID != bobMessage.MessageID || aliceMessage.ServerSeq != 1 || bobMessage.ServerSeq != 1 {
		t.Fatalf("A/B canonical message mismatch: alice=%+v bob=%+v", aliceMessage, bobMessage)
	}

	if err := bob.WriteJSON(message{Type: WebSocketReadType, Payload: gatewayJSON(map[string]int64{"sequence": bobMessage.ServerSeq})}); err != nil {
		t.Fatalf("B mark read: %v", err)
	}
	readE2EFrame(t, bob, WebSocketFrameAccepted)

	repository, err := NewMongoRepository(ctx, e2eEnv("RISK_MESH_MONGO_URI", "mongodb://127.0.0.1:27017/riskmesh?replicaSet=rs0&directConnection=true"), e2eEnv("RISK_MESH_MONGO_DATABASE", "riskmesh"))
	if err != nil {
		t.Fatalf("connect MongoDB: %v", err)
	}
	defer repository.Close(context.Background())

	stored, cursor := waitForE2EReadState(t, repository, aliceMessage.ConversationID, aliceMessage.MessageID, bobID)
	if stored.ServerSeq != 1 || stored.Status != MessageStatusSent || stored.Body != "hello from alice" {
		t.Fatalf("stored Mongo message=%+v", stored)
	}
	bucket, err := repository.getMessageBucket(ctx, aliceMessage.ConversationID, messagePartitionNumber(aliceMessage.ServerSeq))
	if err != nil || len(bucket.Messages) != 1 || bucket.Messages[0].MessageID != aliceMessage.MessageID {
		t.Fatalf("stored Mongo message bucket=%+v err=%v", bucket, err)
	}
	if cursor.UserID != bobID || cursor.LastReadSeq != 1 {
		t.Fatalf("stored Mongo read cursor=%+v", cursor)
	}

	pageBody := getE2EJSON(t, imBase+"/api/v1/im/conversations/"+aliceMessage.ConversationID+"/messages", map[string]string{"X-Actor-User-ID": bobID})
	var page MessagePage
	if err := json.Unmarshal(pageBody, &page); err != nil {
		t.Fatalf("decode B history: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].MessageID != aliceMessage.MessageID || page.Items[0].Status != MessageStatusRead || !page.Items[0].Read {
		t.Fatalf("B read projection=%+v", page)
	}
}

func TestRealMongoServerSequenceIsScopedToConversation(t *testing.T) {
	if os.Getenv("RISK_MESH_IM_E2E") != "1" {
		t.Skip("set RISK_MESH_IM_E2E=1 to run the Docker-backed MongoDB test")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	repository, err := NewMongoRepository(ctx, e2eEnv("RISK_MESH_MONGO_URI", "mongodb://127.0.0.1:27017/riskmesh?replicaSet=rs0&directConnection=true"), e2eEnv("RISK_MESH_MONGO_DATABASE", "riskmesh"))
	if err != nil {
		t.Fatalf("connect MongoDB: %v", err)
	}
	defer repository.Close(context.Background())

	now := time.Now().UTC()
	conversationAB, err := NewConversation("usr_a", "usr_b", now)
	if err != nil {
		t.Fatal(err)
	}
	conversationAC, err := NewConversation("usr_a", "usr_c", now)
	if err != nil {
		t.Fatal(err)
	}
	for _, conversation := range []Conversation{conversationAB, conversationAC} {
		if _, err := repository.GetOrCreateConversation(ctx, conversation); err != nil {
			t.Fatalf("create conversation %s: %v", conversation.ConversationID, err)
		}
	}
	first, err := repository.AppendMessage(ctx, Message{MessageID: "msg_" + uuid.NewString(), ConversationID: conversationAB.ConversationID, SenderUserID: "usr_a", RecipientUserID: "usr_b", ClientMessageID: "ab-1", Type: MessageText, Body: "AB"})
	if err != nil || first.ServerSeq != 1 {
		t.Fatalf("AB first sequence=%d err=%v", first.ServerSeq, err)
	}
	other, err := repository.AppendMessage(ctx, Message{MessageID: "msg_" + uuid.NewString(), ConversationID: conversationAC.ConversationID, SenderUserID: "usr_a", RecipientUserID: "usr_c", ClientMessageID: "ac-1", Type: MessageText, Body: "AC"})
	if err != nil || other.ServerSeq != 1 {
		t.Fatalf("AC first sequence=%d err=%v", other.ServerSeq, err)
	}
	second, err := repository.AppendMessage(ctx, Message{MessageID: "msg_" + uuid.NewString(), ConversationID: conversationAB.ConversationID, SenderUserID: "usr_b", RecipientUserID: "usr_a", ClientMessageID: "ab-2", Type: MessageText, Body: "AB again"})
	if err != nil || second.ServerSeq != 2 {
		t.Fatalf("AB second sequence=%d err=%v", second.ServerSeq, err)
	}
	if value, err := repository.GetConversation(ctx, conversationAC.ConversationID); err != nil || value.LastMessageSeq != 1 {
		t.Fatalf("AC sequence advanced unexpectedly: value=%+v err=%v", value, err)
	}
}

func TestRealMongoAllMessageTypesRoundTrip(t *testing.T) {
	if os.Getenv("RISK_MESH_IM_E2E") != "1" {
		t.Skip("set RISK_MESH_IM_E2E=1 to run the Docker-backed MongoDB message type test")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	repository, err := NewMongoRepository(ctx, e2eEnv("RISK_MESH_MONGO_URI", "mongodb://127.0.0.1:27017/riskmesh?replicaSet=rs0&directConnection=true"), e2eEnv("RISK_MESH_MONGO_DATABASE", "riskmesh"))
	if err != nil {
		t.Fatalf("connect MongoDB: %v", err)
	}
	defer repository.Close(context.Background())
	aliceUser := fakeUser("usr_alice", "NORMAL")
	bobUser := fakeUser("usr_bob", "NORMAL")
	systemUser := fakeUser("usr_system", "SYSTEM")
	directory := newFakeDirectory(aliceUser, bobUser, systemUser)
	service := NewService(repository, directory, nil, nil)
	conversation, err := service.GetOrCreateConversation(ctx, "usr_alice", "usr_bob")
	if err != nil {
		t.Fatal(err)
	}
	var quoteTarget string
	for index, testCase := range qualityNormalMessageCases() {
		input := testCase.build(quoteTarget)
		input.ConversationID = conversation.ConversationID
		input.SenderUserID = "usr_alice"
		input.RecipientUserID = "usr_bob"
		input.ClientMessageID = "mongo-type-" + string(rune('a'+index))
		value, sendErr := service.SendMessage(ctx, input)
		if sendErr != nil || value.ServerSeq != int64(index+1) || value.Type != testCase.typeValue {
			t.Fatalf("Mongo send %s value=%+v err=%v", testCase.typeValue, value, sendErr)
		}
		if testCase.typeValue == MessageText {
			quoteTarget = value.MessageID
		}
	}
	page, err := service.ListMessages(ctx, "usr_bob", conversation.ConversationID, 0, 0, 100)
	if err != nil || len(page.Items) != len(qualityNormalMessageCases()) {
		t.Fatalf("Mongo message page=%+v err=%v", page, err)
	}
	bucket, err := repository.getMessageBucket(ctx, conversation.ConversationID, 0)
	if err != nil || len(bucket.Messages) != len(qualityNormalMessageCases()) {
		t.Fatalf("Mongo message bucket=%+v err=%v", bucket, err)
	}
	if _, err := service.MarkRead(ctx, "usr_bob", conversation.ConversationID, int64(len(page.Items))); err != nil {
		t.Fatal(err)
	}
	retracted, err := service.RetractMessage(ctx, "usr_alice", conversation.ConversationID, page.Items[0].MessageID)
	if err != nil || retracted.Status != MessageStatusRetracted || !retracted.Deleted {
		t.Fatalf("Mongo retract=%+v err=%v", retracted, err)
	}
	for index, typeValue := range qualityNotificationTypes() {
		value, sendErr := service.SendMessage(ctx, SendMessageInput{SenderUserID: "usr_system", RecipientUserID: "usr_alice", ClientMessageID: "mongo-notice-" + string(rune('a'+index)), Type: typeValue, Content: MessageContent{Notification: &MessageNotification{Kind: "mongo." + string(typeValue), Body: "notification"}}})
		if sendErr != nil || value.Type != typeValue || value.Category != MessageCategoryNotification {
			t.Fatalf("Mongo notification %s value=%+v err=%v", typeValue, value, sendErr)
		}
	}
}

func createE2EUser(t *testing.T, baseURL, actorID, bootstrapToken, username, accountType string) string {
	t.Helper()
	body, err := json.Marshal(map[string]string{"username": username, "accountType": accountType})
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, strings.TrimRight(baseURL, "/")+"/api/v1/users", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	if actorID != "" {
		request.Header.Set("X-Actor-User-ID", actorID)
	}
	if bootstrapToken != "" {
		request.Header.Set("X-Bootstrap-Token", bootstrapToken)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("create %s user: %v", accountType, err)
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create %s user status=%d body=%s", accountType, response.StatusCode, responseBody)
	}
	var value struct {
		UserID string `json:"userId"`
	}
	if err := json.Unmarshal(responseBody, &value); err != nil || value.UserID == "" {
		t.Fatalf("create %s user response=%s err=%v", accountType, responseBody, err)
	}
	return value.UserID
}

func dialE2EWebSocket(t *testing.T, baseURL, actorID, recipientID string) *websocket.Conn {
	t.Helper()
	wsBase := strings.TrimRight(baseURL, "/")
	wsBase = strings.Replace(wsBase, "https://", "wss://", 1)
	wsBase = strings.Replace(wsBase, "http://", "ws://", 1)
	connection, response, err := websocket.DefaultDialer.Dial(wsBase+"/ws?recipientUserId="+recipientID, http.Header{"X-Actor-User-ID": []string{actorID}})
	if err != nil {
		if response != nil {
			t.Fatalf("WebSocket dial status=%d: %v", response.StatusCode, err)
		}
		t.Fatalf("WebSocket dial: %v", err)
	}
	if err := connection.SetReadDeadline(time.Now().Add(15 * time.Second)); err != nil {
		t.Fatalf("set WebSocket deadline: %v", err)
	}
	return connection
}

func readE2EFrame(t *testing.T, connection *websocket.Conn, frameType string) serverMessage {
	t.Helper()
	for {
		var frame serverMessage
		if err := connection.ReadJSON(&frame); err != nil {
			t.Fatalf("read WebSocket frame %s: %v", frameType, err)
		}
		if frame.Type == frameType {
			return frame
		}
	}
}

func readE2EMessage(t *testing.T, connection *websocket.Conn) Message {
	t.Helper()
	frame := readE2EFrame(t, connection, WebSocketFrameMessage)
	var value Message
	if err := json.Unmarshal(frame.Payload, &value); err != nil {
		t.Fatalf("decode WebSocket message: %v", err)
	}
	return value
}

func readE2EMessageAfterAccepted(t *testing.T, connection *websocket.Conn) Message {
	t.Helper()
	accepted := false
	var value Message
	haveMessage := false
	for {
		var frame serverMessage
		if err := connection.ReadJSON(&frame); err != nil {
			t.Fatalf("read WebSocket send result: %v", err)
		}
		switch frame.Type {
		case WebSocketFrameAccepted:
			accepted = true
		case WebSocketFrameMessage:
			if err := json.Unmarshal(frame.Payload, &value); err != nil {
				t.Fatalf("decode WebSocket message: %v", err)
			}
			haveMessage = true
		}
		if accepted && haveMessage {
			return value
		}
	}
}

func waitForE2EReadState(t *testing.T, repository *MongoRepository, conversationID, messageID, userID string) (Message, ReadCursor) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	var lastErr error
	for {
		message, messageErr := repository.GetMessage(ctx, conversationID, messageID)
		if messageErr != nil {
			lastErr = messageErr
		} else {
			cursor, cursorErr := repository.GetReadCursor(ctx, conversationID, userID)
			if cursorErr == nil && cursor.LastReadSeq >= message.ServerSeq {
				return message, cursor
			}
			lastErr = cursorErr
		}
		timer := time.NewTimer(100 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			t.Fatalf("wait Mongo message/read state: %v (last=%v)", ctx.Err(), lastErr)
		case <-timer.C:
		}
	}
}

func getE2EJSON(t *testing.T, url string, headers map[string]string) []byte {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET %s status=%d body=%s", url, response.StatusCode, body)
	}
	return body
}

func e2eEnv(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}
