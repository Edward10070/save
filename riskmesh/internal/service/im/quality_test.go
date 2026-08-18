package im

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/riskmesh/riskmesh/internal/service/user"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/httpapi"
)

type qualityMessageCase struct {
	typeValue MessageType
	build     func(replyTo string) SendMessageInput
}

func qualityNormalMessageCases() []qualityMessageCase {
	return []qualityMessageCase{
		{typeValue: MessageText, build: func(string) SendMessageInput {
			return SendMessageInput{Type: MessageText, Body: "hello Bob", Content: MessageContent{Text: "hello Bob"}, Mentions: []MessageMention{{UserID: "usr_bob", DisplayName: "Bob", Start: 6, Length: 3}}}
		}},
		{typeValue: MessageVoice, build: func(string) SendMessageInput {
			return SendMessageInput{Type: MessageVoice, Content: MessageContent{URL: "https://cdn.example/quality.ogg", MIMEType: "audio/ogg", DurationMS: 1200, SizeBytes: 4096}}
		}},
		{typeValue: MessageImage, build: func(string) SendMessageInput {
			return SendMessageInput{Type: MessageImage, Content: MessageContent{URL: "https://cdn.example/quality.webp", ThumbnailURL: "https://cdn.example/quality-thumb.webp", MIMEType: "image/webp", Width: 320, Height: 240, SizeBytes: 8192}}
		}},
		{typeValue: MessageVideo, build: func(string) SendMessageInput {
			return SendMessageInput{Type: MessageVideo, Content: MessageContent{URL: "https://cdn.example/quality.mp4", MIMEType: "video/mp4", DurationMS: 5000, Width: 1280, Height: 720, SizeBytes: 16384}}
		}},
		{typeValue: MessageRichText, build: func(string) SendMessageInput {
			return SendMessageInput{Type: MessageRichText, Content: MessageContent{Text: "hello Bob", HTML: "<p>hello <strong>Bob</strong></p>"}, Mentions: []MessageMention{{UserID: "usr_bob", DisplayName: "Bob", Start: 6, Length: 3}}}
		}},
		{typeValue: MessageQuote, build: func(replyTo string) SendMessageInput {
			return SendMessageInput{Type: MessageQuote, Body: "acknowledged", Content: MessageContent{Text: "acknowledged", Quote: &MessageQuoteContent{MessageID: replyTo}}}
		}},
	}
}

func qualityNotificationTypes() []MessageType {
	return []MessageType{MessageSystemNotice, MessageNotificationFriendRequest, MessageNotificationFriendAccepted, MessageNotificationSystem}
}

func TestAllMessageTypesServicePersistenceReadAndRetract(t *testing.T) {
	directory := newFakeDirectory(fakeUser("usr_alice", user.AccountNormal), fakeUser("usr_bob", user.AccountNormal), fakeUser("usr_system", user.AccountSystem))
	service := NewService(NewMemoryRepository(), directory, bus.NoopPublisher{}, nil)
	conversation, err := service.GetOrCreateConversation(t.Context(), "usr_alice", "usr_bob")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.SendMessage(t.Context(), SendMessageInput{ConversationID: conversation.ConversationID, SenderUserID: "usr_alice", RecipientUserID: "usr_bob", Type: MessageQuote, Content: MessageContent{Quote: &MessageQuoteContent{MessageID: "missing-message"}}}); !errors.Is(err, ErrMessageNotFound) {
		t.Fatalf("quote with missing target err=%v", err)
	}

	sent := make([]Message, 0, len(qualityNormalMessageCases()))
	var quoteTarget string
	for index, testCase := range qualityNormalMessageCases() {
		input := testCase.build(quoteTarget)
		input.ConversationID = conversation.ConversationID
		input.SenderUserID = "usr_alice"
		input.RecipientUserID = "usr_bob"
		input.ClientMessageID = "quality-normal-" + string(rune('a'+index))
		value, sendErr := service.SendMessage(t.Context(), input)
		if sendErr != nil {
			t.Fatalf("send %s: %v", testCase.typeValue, sendErr)
		}
		if value.Type != testCase.typeValue || value.Category != MessageCategoryNormal || value.Status != MessageStatusSent || value.ServerSeq != int64(index+1) {
			t.Fatalf("normalized %s message=%+v", testCase.typeValue, value)
		}
		if validateErr := value.Validate(); validateErr != nil {
			t.Fatalf("stored %s message is invalid: %v", testCase.typeValue, validateErr)
		}
		if testCase.typeValue == MessageText {
			quoteTarget = value.MessageID
		}
		sent = append(sent, value)
	}
	if sent[len(sent)-1].Type != MessageQuote || sent[len(sent)-1].Content.Quote.MessageID != quoteTarget || sent[len(sent)-1].ReplyToMessageID != quoteTarget {
		t.Fatalf("quote was not normalized: %+v", sent[len(sent)-1])
	}
	if sent[len(sent)-1].Content.Quote.SenderUserID != "usr_alice" || sent[len(sent)-1].Content.Quote.Preview != "hello Bob" {
		t.Fatalf("quote metadata was not enriched: %+v", sent[len(sent)-1].Content.Quote)
	}

	history, err := service.ListMessages(t.Context(), "usr_bob", conversation.ConversationID, 0, 0, 100)
	if err != nil || len(history.Items) != len(sent) {
		t.Fatalf("normal history=%+v err=%v", history, err)
	}
	for index, value := range history.Items {
		if value.Type != sent[index].Type || value.ServerSeq != int64(index+1) {
			t.Fatalf("history item[%d]=%+v want=%+v", index, value, sent[index])
		}
	}
	if _, err := service.MarkRead(t.Context(), "usr_bob", conversation.ConversationID, int64(len(sent))); err != nil {
		t.Fatal(err)
	}
	readHistory, err := service.ListMessages(t.Context(), "usr_bob", conversation.ConversationID, 0, 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range readHistory.Items {
		if !value.Read || value.Status != MessageStatusRead {
			t.Fatalf("message was not marked read: %+v", value)
		}
	}
	for _, value := range sent {
		retracted, retractErr := service.RetractMessage(t.Context(), "usr_alice", conversation.ConversationID, value.MessageID)
		if retractErr != nil || retracted.Status != MessageStatusRetracted || !retracted.Deleted {
			t.Fatalf("retract %s value=%+v err=%v", value.Type, retracted, retractErr)
		}
	}
	finalHistory, err := service.ListMessages(t.Context(), "usr_bob", conversation.ConversationID, 0, 0, 100)
	if err != nil || len(finalHistory.Items) != len(sent) {
		t.Fatalf("history after retract=%+v err=%v", finalHistory, err)
	}
	for _, value := range finalHistory.Items {
		if value.Status != MessageStatusRetracted || !value.Deleted || value.Body != "" || value.Content != (MessageContent{}) {
			t.Fatalf("retracted message retained content: %+v", value)
		}
	}

	for index, typeValue := range qualityNotificationTypes() {
		value, sendErr := service.SendMessage(t.Context(), SendMessageInput{SenderUserID: "usr_system", RecipientUserID: "usr_alice", ClientMessageID: "quality-notice-" + string(rune('a'+index)), Type: typeValue, Content: MessageContent{Notification: &MessageNotification{Kind: "quality." + string(typeValue), Title: "Quality", Body: "notification body"}}})
		if sendErr != nil {
			t.Fatalf("send notification %s: %v", typeValue, sendErr)
		}
		if value.Type != typeValue || value.Category != MessageCategoryNotification || value.Content.Notification == nil || value.Content.Notification.Kind != "quality."+string(typeValue) || value.Status != MessageStatusSent || value.ServerSeq != int64(index+1) {
			t.Fatalf("notification %s value=%+v", typeValue, value)
		}
		if err := value.Validate(); err != nil {
			t.Fatalf("notification %s invalid: %v", typeValue, err)
		}
	}
}

func TestAllMessageTypesRejectMalformedPayloads(t *testing.T) {
	base := Message{MessageID: "msg-quality", ConversationID: "cnv-quality", SenderUserID: "usr_alice", RecipientUserID: "usr_bob", Category: MessageCategoryNormal}
	cases := []struct {
		name  string
		value Message
	}{
		{name: "text requires body", value: func() Message { value := base; value.Type = MessageText; return value }()},
		{name: "voice requires https URL", value: func() Message {
			value := base
			value.Type = MessageVoice
			value.Content.URL = "file:///tmp/voice.ogg"
			return value
		}()},
		{name: "image rejects invalid thumbnail", value: func() Message {
			value := base
			value.Type = MessageImage
			value.Content.URL = "https://cdn.example/image.webp"
			value.Content.ThumbnailURL = "javascript:alert(1)"
			return value
		}()},
		{name: "video rejects negative duration", value: func() Message {
			value := base
			value.Type = MessageVideo
			value.Content.URL = "https://cdn.example/video.mp4"
			value.Content.DurationMS = -1
			return value
		}()},
		{name: "rich text requires content", value: func() Message { value := base; value.Type = MessageRichText; return value }()},
		{name: "quote requires target", value: func() Message { value := base; value.Type = MessageQuote; return value }()},
		{name: "notification requires kind", value: func() Message {
			value := base
			value.Type = MessageNotificationSystem
			value.Category = MessageCategoryNotification
			value.Content.Notification = &MessageNotification{Body: "missing kind"}
			return value
		}()},
		{name: "mention range must fit text", value: func() Message {
			value := base
			value.Type = MessageText
			value.Body = "hi"
			value.Mentions = []MessageMention{{UserID: "usr_bob", Start: 1, Length: 4}}
			return value
		}()},
		{name: "mention count is bounded", value: func() Message {
			value := base
			value.Type = MessageText
			value.Body = "mentions"
			value.Mentions = make([]MessageMention, MaxMessageMentions+1)
			for index := range value.Mentions {
				value.Mentions[index] = MessageMention{UserID: "usr_bob", Start: 0, Length: 1}
			}
			return value
		}()},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if err := testCase.value.Validate(); err == nil {
				t.Fatalf("malformed message was accepted: %+v", testCase.value)
			}
		})
	}
}

func TestHTTPAllMessageTypesQuality(t *testing.T) {
	directory := newFakeDirectory(fakeUser("usr_alice", user.AccountNormal), fakeUser("usr_bob", user.AccountNormal), fakeUser("usr_system", user.AccountSystem))
	service := NewService(NewMemoryRepository(), directory, bus.NoopPublisher{}, nil)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := httpapi.NewMuxWithOpenAPISpec("im-service", "test", logger, nil, nil, OpenAPISpec())
	NewHTTPHandler(service).Register(mux)
	handler := httpapi.Handler(mux, logger)
	normalHeaders := map[string]string{"X-Actor-User-ID": "usr_alice"}
	conversationResponse := doIMJSON(t, handler, http.MethodPost, "/api/v1/im/conversations", `{"recipientUserId":"usr_bob"}`, normalHeaders)
	if conversationResponse.Code != http.StatusOK {
		t.Fatalf("create conversation status=%d body=%s", conversationResponse.Code, conversationResponse.Body.String())
	}
	var conversation Conversation
	if err := json.Unmarshal(conversationResponse.Body.Bytes(), &conversation); err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/im/conversations/" + conversation.ConversationID + "/messages"
	var quoteTarget string
	for index, testCase := range qualityNormalMessageCases() {
		input := testCase.build(quoteTarget)
		input.ClientMessageID = "http-quality-" + string(rune('a'+index))
		request := messageRequest{RecipientUserID: "usr_bob", ClientMessageID: input.ClientMessageID, Type: input.Type, Category: input.Category, Body: input.Body, Content: input.Content, Mentions: input.Mentions, ReplyToMessageID: input.ReplyToMessageID}
		payload, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		response := doIMJSON(t, handler, http.MethodPost, path, string(payload), normalHeaders)
		if response.Code != http.StatusCreated {
			t.Fatalf("send %s status=%d body=%s", testCase.typeValue, response.Code, response.Body.String())
		}
		var value Message
		if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil {
			t.Fatal(err)
		}
		if value.Type != testCase.typeValue || value.Category != MessageCategoryNormal || value.ServerSeq != int64(index+1) {
			t.Fatalf("http %s value=%+v", testCase.typeValue, value)
		}
		if err := value.Validate(); err != nil {
			t.Fatalf("http %s invalid: %v", testCase.typeValue, err)
		}
		if testCase.typeValue == MessageText {
			quoteTarget = value.MessageID
		}
	}
	for index, typeValue := range qualityNotificationTypes() {
		request := messageRequest{RecipientUserID: "usr_alice", ClientMessageID: "http-notice-" + string(rune('a'+index)), Type: typeValue, Content: MessageContent{Notification: &MessageNotification{Kind: "http." + string(typeValue), Title: "HTTP", Body: "notification"}}}
		payload, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		response := doIMJSON(t, handler, http.MethodPost, "/api/v1/im/system-notices", string(payload), map[string]string{"X-Actor-User-ID": "usr_system"})
		if response.Code != http.StatusCreated {
			t.Fatalf("send HTTP notification %s status=%d body=%s", typeValue, response.Code, response.Body.String())
		}
		var value Message
		if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil || value.Type != typeValue || value.ServerSeq != int64(index+1) || value.Category != MessageCategoryNotification || value.Content.Notification == nil {
			t.Fatalf("http notification %s value=%+v err=%v", typeValue, value, err)
		}
	}
	history := doIMJSON(t, handler, http.MethodGet, path+"?limit=100", "", normalHeaders)
	if history.Code != http.StatusOK {
		t.Fatalf("http history status=%d body=%s", history.Code, history.Body.String())
	}
	var page MessagePage
	if err := json.Unmarshal(history.Body.Bytes(), &page); err != nil || len(page.Items) != len(qualityNormalMessageCases()) {
		t.Fatalf("http history page=%+v err=%v", page, err)
	}
	for index, testCase := range qualityNormalMessageCases() {
		if page.Items[index].Type != testCase.typeValue {
			t.Fatalf("http history item[%d]=%+v", index, page.Items[index])
		}
	}
}

func TestWebSocketAllNormalMessageTypesQuality(t *testing.T) {
	directory := newFakeDirectory(fakeUser("usr_alice", user.AccountNormal), fakeUser("usr_bob", user.AccountNormal))
	service := NewService(NewMemoryRepository(), directory, bus.NoopPublisher{}, nil)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mux := httpapi.NewMux("im-gateway", "test", logger, nil, nil)
	mux.Handle("GET /ws", NewGateway(NewHub(logger), service))
	server := httptest.NewServer(httpapi.Handler(mux, logger))
	defer server.Close()
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws?recipientUserId=usr_bob"
	connection, response, err := websocket.DefaultDialer.Dial(wsURL, http.Header{"X-Actor-User-ID": []string{"usr_alice"}})
	if err != nil {
		if response != nil {
			t.Fatalf("dial status=%d err=%v", response.StatusCode, err)
		}
		t.Fatal(err)
	}
	defer connection.Close()
	_ = connection.SetReadDeadline(testWebSocketDeadline())
	var history serverMessage
	if err := connection.ReadJSON(&history); err != nil || history.Type != WebSocketFrameHistory {
		t.Fatalf("history=%+v err=%v", history, err)
	}
	var quoteTarget string
	for index, testCase := range qualityNormalMessageCases() {
		input := testCase.build(quoteTarget)
		clientID := "ws-quality-" + string(rune('a'+index))
		if err := connection.WriteJSON(message{Type: string(testCase.typeValue), ClientMessageID: clientID, Payload: gatewayJSON(gatewayPayload{RecipientUserID: "usr_bob", Body: input.Body, Content: input.Content, Mentions: input.Mentions, ReplyToMessageID: input.ReplyToMessageID})}); err != nil {
			t.Fatal(err)
		}
		var frame serverMessage
		if err := connection.ReadJSON(&frame); err != nil {
			t.Fatalf("read %s: %v", testCase.typeValue, err)
		}
		if frame.Type != WebSocketFrameMessage || frame.ClientMessageID != clientID {
			t.Fatalf("websocket frame for %s=%+v", testCase.typeValue, frame)
		}
		var value Message
		if err := json.Unmarshal(frame.Payload, &value); err != nil || value.Type != testCase.typeValue || value.ServerSeq != int64(index+1) {
			t.Fatalf("websocket %s value=%+v err=%v", testCase.typeValue, value, err)
		}
		if testCase.typeValue == MessageText {
			quoteTarget = value.MessageID
		}
	}
	page, err := service.ListMessages(t.Context(), "usr_bob", "cnv_"+conversationDigest("usr_alice", "usr_bob"), 0, 0, 100)
	if err != nil || len(page.Items) != len(qualityNormalMessageCases()) {
		t.Fatalf("websocket persistence page=%+v err=%v", page, err)
	}
}

func testWebSocketDeadline() time.Time {
	return time.Now().Add(3 * time.Second)
}
