package im

import (
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestConversationAndMessageValidation(t *testing.T) {
	a, b, key, err := CanonicalParticipants(" usr-b ", "usr-a")
	if err != nil || a != "usr-a" || b != "usr-b" || key != "usr-a:usr-b" {
		t.Fatalf("canonical participants a=%q b=%q key=%q err=%v", a, b, key, err)
	}
	for _, values := range [][2]string{{"", "b"}, {"a", ""}, {"a", "a"}} {
		if _, _, _, err := CanonicalParticipants(values[0], values[1]); !errors.Is(err, ErrInvalidConversation) {
			t.Errorf("invalid participants=%v err=%v", values, err)
		}
	}
	conversation, err := NewConversation("usr-a", "usr-b", time.Now().UTC())
	if err != nil || !conversation.HasParticipant("usr-a") || conversation.HasParticipant("usr-c") {
		t.Fatalf("conversation=%+v err=%v", conversation, err)
	}
	valid := Message{MessageID: "msg-1", ConversationID: conversation.ConversationID, SenderUserID: "usr-a", RecipientUserID: "usr-b", Type: MessageText, Body: "hello"}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid message: %v", err)
	}
	cases := []Message{
		{},
		func() Message { value := valid; value.SenderUserID = value.RecipientUserID; return value }(),
		func() Message { value := valid; value.Type = "UNKNOWN"; return value }(),
		func() Message { value := valid; value.Body = " "; return value }(),
		func() Message { value := valid; value.Body = string(make([]byte, MaxMessageBodyBytes+1)); return value }(),
	}
	for _, value := range cases {
		if err := value.Validate(); err == nil {
			t.Errorf("invalid message was accepted: %+v", value)
		}
	}
	encoded := encodeCursor(cursor{Time: time.Now().UTC(), ID: "id-1"})
	decoded, err := decodeCursor(encoded)
	if err != nil || decoded.ID != "id-1" {
		t.Fatalf("cursor decoded=%+v err=%v", decoded, err)
	}
	if _, err := decodeCursor("invalid"); !errors.Is(err, ErrInvalidConversation) {
		t.Fatalf("invalid cursor=%v", err)
	}
}

func TestParseMessageTypeIsTheTransportTypeBoundary(t *testing.T) {
	cases := map[string]MessageType{
		"":              MessageText,
		"MESSAGE":       MessageText,
		"text":          MessageText,
		" voice ":       MessageVoice,
		"SYSTEM_NOTICE": MessageSystemNotice,
	}
	for input, want := range cases {
		got, err := ParseMessageType(input)
		if err != nil || got != want {
			t.Errorf("ParseMessageType(%q)=%q err=%v, want %q", input, got, err, want)
		}
	}
	if _, err := ParseMessageType("unknown"); !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("unknown message type error=%v", err)
	}
	if !MessageNotificationSystem.IsNotification() || MessageNotificationSystem.Category() != MessageCategoryNotification {
		t.Fatal("notification type classification failed")
	}
	if !MessageImage.IsValid() || MessageImage.IsNotification() || MessageImage.Category() != MessageCategoryNormal {
		t.Fatal("normal type classification failed")
	}
}

func TestMessageTypesNormalizeContentAndMentions(t *testing.T) {
	base := Message{MessageID: "msg-type", ConversationID: "cnv-1", SenderUserID: "usr-a", RecipientUserID: "usr-b", Category: MessageCategoryNormal}
	cases := []struct {
		name  string
		typeV MessageType
		value Message
	}{
		{name: "text", typeV: MessageText, value: Message{Body: "hello"}},
		{name: "voice", typeV: MessageVoice, value: Message{Content: MessageContent{URL: "https://cdn.example/voice.ogg", MIMEType: "audio/ogg", DurationMS: 1200}}},
		{name: "image", typeV: MessageImage, value: Message{Content: MessageContent{URL: "https://cdn.example/image.webp", Width: 320, Height: 240}}},
		{name: "video", typeV: MessageVideo, value: Message{Content: MessageContent{URL: "https://cdn.example/video.mp4", MIMEType: "video/mp4", DurationMS: 5000}}},
		{name: "rich text", typeV: MessageRichText, value: Message{Content: MessageContent{HTML: "<p>hello</p>"}}},
		{name: "quote", typeV: MessageQuote, value: Message{Content: MessageContent{Quote: &MessageQuoteContent{MessageID: "msg-original", Preview: "quoted"}}, ReplyToMessageID: "msg-original"}},
		{name: "system notification", typeV: MessageNotificationSystem, value: Message{Category: MessageCategoryNotification, Content: MessageContent{Notification: &MessageNotification{Kind: "RISK_ALERT", Title: "Risk", Body: "action required"}}}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			value := base
			value.Type = testCase.typeV
			value.Body = testCase.value.Body
			value.Category = testCase.value.Category
			value.Content = testCase.value.Content
			value.ReplyToMessageID = testCase.value.ReplyToMessageID
			value.Mentions = []MessageMention{{UserID: "usr-b", DisplayName: "Bob", Start: 0, Length: 4}}
			if err := value.Validate(); err != nil {
				t.Fatalf("validate %s: %v", testCase.typeV, err)
			}
		})
	}
	invalid := base
	invalid.Type = MessageVoice
	if err := invalid.Validate(); !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("voice without URL=%v", err)
	}
	invalid = base
	invalid.Type = MessageNotificationSystem
	invalid.Category = MessageCategoryNotification
	if err := invalid.Validate(); !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("notification without envelope=%v", err)
	}
	invalid = base
	invalid.Type = MessageText
	invalid.Body = "hello"
	invalid.Mentions = []MessageMention{{UserID: "", Start: 0, Length: 1}}
	if err := invalid.Validate(); !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("invalid mention=%v", err)
	}
	normalized := NormalizeSendMessageInput(SendMessageInput{SenderUserID: "usr-a", RecipientUserID: "usr-b", Type: MessageNotificationFriendRequest, Body: "friend request"})
	if normalized.Category != MessageCategoryNotification || normalized.Content.Notification == nil || normalized.Content.Notification.Kind != string(MessageNotificationFriendRequest) {
		t.Fatalf("normalized notification=%+v", normalized)
	}
}

func TestMemoryRepositoryMessageOrderingPaginationAndReadCursor(t *testing.T) {
	repository := NewMemoryRepository()
	now := time.Now().UTC().Truncate(time.Microsecond)
	conversation := Conversation{ConversationID: "cnv-1", ParticipantKey: "usr-a:usr-b", ParticipantA: "usr-a", ParticipantB: "usr-b", CreatedAt: now, UpdatedAt: now}
	if _, err := repository.GetOrCreateConversation(t.Context(), conversation); err != nil {
		t.Fatal(err)
	}
	if got, err := repository.GetOrCreateConversation(t.Context(), Conversation{ConversationID: "cnv-2", ParticipantKey: conversation.ParticipantKey, ParticipantA: "usr-a", ParticipantB: "usr-b"}); err != nil || got.ConversationID != "cnv-1" {
		t.Fatalf("idempotent conversation=%+v err=%v", got, err)
	}
	if _, err := repository.GetOrCreateConversation(t.Context(), Conversation{}); !errors.Is(err, ErrInvalidConversation) {
		t.Fatalf("invalid conversation=%v", err)
	}
	for index, body := range []string{"one", "two", "three"} {
		message, err := repository.AppendMessage(t.Context(), Message{MessageID: "msg-" + string(rune('1'+index)), ConversationID: "cnv-1", SenderUserID: "usr-a", RecipientUserID: "usr-b", ClientMessageID: "client-" + string(rune('1'+index)), Type: MessageText, Body: body, CreatedAt: now.Add(time.Duration(index) * time.Second)})
		if err != nil || message.ServerSeq != int64(index+1) {
			t.Fatalf("append message=%+v err=%v", message, err)
		}
	}
	latest, err := repository.ListMessages(t.Context(), "cnv-1", 0, 0, 10)
	if err != nil || len(latest.Items) != 3 || latest.Items[0].ServerSeq != 1 || latest.Items[2].Body != "three" {
		t.Fatalf("conversation message partition=%+v err=%v", latest, err)
	}
	storedConversation, err := repository.GetConversation(t.Context(), "cnv-1")
	if err != nil || storedConversation.LastMessagePreview != "three" || storedConversation.LastMessageType != MessageText {
		t.Fatalf("conversation last message metadata=%+v err=%v", storedConversation, err)
	}
	duplicate, err := repository.AppendMessage(t.Context(), Message{MessageID: "msg-retry", ConversationID: "cnv-1", SenderUserID: "usr-a", RecipientUserID: "usr-b", ClientMessageID: "client-2", Type: MessageText, Body: "two"})
	if err != nil || duplicate.MessageID != "msg-2" || duplicate.ServerSeq != 2 {
		t.Fatalf("duplicate message=%+v err=%v", duplicate, err)
	}
	if _, err := repository.AppendMessage(t.Context(), Message{MessageID: "missing", ConversationID: "missing", SenderUserID: "usr-a", RecipientUserID: "usr-b", Type: MessageText, Body: "x"}); !errors.Is(err, ErrConversationNotFound) {
		t.Fatalf("missing conversation append=%v", err)
	}
	page, err := repository.ListMessages(t.Context(), "cnv-1", 0, 0, 2)
	if err != nil || len(page.Items) != 2 || page.Items[0].ServerSeq != 2 || page.Items[1].ServerSeq != 3 || page.NextCursor != "2" {
		t.Fatalf("latest page=%+v err=%v", page, err)
	}
	forward, err := repository.ListMessages(t.Context(), "cnv-1", 0, 1, 1)
	if err != nil || len(forward.Items) != 1 || forward.Items[0].ServerSeq != 2 || forward.NextCursor != "2" {
		t.Fatalf("forward page=%+v err=%v", forward, err)
	}
	older, err := repository.ListMessages(t.Context(), "cnv-1", 3, 0, 10)
	if err != nil || len(older.Items) != 2 || older.Items[0].ServerSeq != 1 || older.Items[1].ServerSeq != 2 {
		t.Fatalf("older page=%+v err=%v", older, err)
	}
	if _, err := repository.ListMessages(t.Context(), "missing", 0, 0, 10); !errors.Is(err, ErrConversationNotFound) {
		t.Fatalf("missing history=%v", err)
	}

	read, err := repository.MarkRead(t.Context(), ReadCursor{ConversationID: "cnv-1", UserID: "usr-a", LastReadSeq: 2})
	if err != nil || read.LastReadSeq != 2 {
		t.Fatalf("mark read=%+v err=%v", read, err)
	}
	read, err = repository.MarkRead(t.Context(), ReadCursor{ConversationID: "cnv-1", UserID: "usr-a", LastReadSeq: 1})
	if err != nil || read.LastReadSeq != 2 {
		t.Fatalf("read cursor regressed=%+v err=%v", read, err)
	}
	if got, err := repository.GetReadCursor(t.Context(), "cnv-1", "usr-a"); err != nil || got.LastReadSeq != 2 {
		t.Fatalf("get read=%+v err=%v", got, err)
	}
	if got, err := repository.GetReadCursor(t.Context(), "cnv-1", "usr-b"); err != nil || got.LastReadSeq != 0 {
		t.Fatalf("empty read=%+v err=%v", got, err)
	}
	if normalizeIMLimit(0) != 50 || normalizeIMLimit(101) != 100 || normalizeIMLimit(10) != 10 {
		t.Fatal("IM limit normalization failed")
	}
	retracted, err := repository.RetractMessage(t.Context(), "cnv-1", "msg-1", "usr-a", time.Now().UTC())
	if err != nil || retracted.Status != MessageStatusRetracted || retracted.Body != "" || !retracted.Deleted {
		t.Fatalf("retract message=%+v err=%v", retracted, err)
	}
	if got, err := repository.GetConversation(t.Context(), "cnv-1"); err != nil || got.LastMessageDeleted || got.LastMessagePreview != "three" {
		t.Fatalf("older retract changed last-message metadata=%+v err=%v", got, err)
	}
	if got, err := repository.GetMessage(t.Context(), "cnv-1", "msg-1"); err != nil || got.Status != MessageStatusRetracted {
		t.Fatalf("get retracted message=%+v err=%v", got, err)
	}
}

func TestMemoryRepositoryAllocatesContiguousServerSequencesConcurrently(t *testing.T) {
	repository := NewMemoryRepository()
	conversation := Conversation{ConversationID: "cnv-seq", ParticipantKey: "usr-a:usr-b", ParticipantA: "usr-a", ParticipantB: "usr-b", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	if _, err := repository.GetOrCreateConversation(t.Context(), conversation); err != nil {
		t.Fatal(err)
	}
	const total = 100
	sequences := make(chan int64, total)
	var group sync.WaitGroup
	for index := 0; index < total; index++ {
		index := index
		group.Add(1)
		go func() {
			defer group.Done()
			message, err := repository.AppendMessage(t.Context(), Message{MessageID: "seq-msg-" + string(rune('a'+index%26)) + string(rune('A'+index/26)), ConversationID: "cnv-seq", SenderUserID: "usr-a", RecipientUserID: "usr-b", Type: MessageText, Body: "seq"})
			if err != nil {
				t.Errorf("append: %v", err)
				return
			}
			sequences <- message.ServerSeq
		}()
	}
	group.Wait()
	close(sequences)
	seen := make(map[int64]bool, total)
	for sequence := range sequences {
		if seen[sequence] {
			t.Fatalf("duplicate server sequence=%d", sequence)
		}
		seen[sequence] = true
	}
	if len(seen) != total {
		t.Fatalf("sequence count=%d want=%d", len(seen), total)
	}
	for sequence := int64(1); sequence <= total; sequence++ {
		if !seen[sequence] {
			t.Fatalf("missing server sequence=%d", sequence)
		}
	}
}

func TestMemoryRepositoryServerSequenceIsScopedToConversation(t *testing.T) {
	repository := NewMemoryRepository()
	now := time.Now().UTC()
	conversations := []Conversation{
		{ConversationID: "cnv-ab", ParticipantKey: "usr-a:usr-b", ParticipantA: "usr-a", ParticipantB: "usr-b", CreatedAt: now, UpdatedAt: now},
		{ConversationID: "cnv-ac", ParticipantKey: "usr-a:usr-c", ParticipantA: "usr-a", ParticipantB: "usr-c", CreatedAt: now, UpdatedAt: now},
	}
	for _, conversation := range conversations {
		if _, err := repository.GetOrCreateConversation(t.Context(), conversation); err != nil {
			t.Fatal(err)
		}
	}
	for index, conversation := range conversations {
		value, err := repository.AppendMessage(t.Context(), Message{MessageID: "scoped-msg-" + string(rune('a'+index)), ConversationID: conversation.ConversationID, SenderUserID: conversation.ParticipantA, RecipientUserID: conversation.ParticipantB, Type: MessageText, Body: "hello"})
		if err != nil || value.ServerSeq != 1 {
			t.Fatalf("conversation %s sequence=%d err=%v", conversation.ConversationID, value.ServerSeq, err)
		}
	}
	for _, conversation := range conversations {
		stored, err := repository.GetConversation(t.Context(), conversation.ConversationID)
		if err != nil || stored.LastMessageSeq != 1 {
			t.Fatalf("conversation %s last sequence=%d err=%v", conversation.ConversationID, stored.LastMessageSeq, err)
		}
	}
}

func TestMemoryRepositoryStoresBoundedConversationPartitions(t *testing.T) {
	repository := NewMemoryRepository()
	conversation := Conversation{ConversationID: "cnv-buckets", ParticipantKey: "usr-a:usr-b", ParticipantA: "usr-a", ParticipantB: "usr-b", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	if _, err := repository.GetOrCreateConversation(t.Context(), conversation); err != nil {
		t.Fatal(err)
	}
	for sequence := int64(1); sequence <= MessagePartitionSize+1; sequence++ {
		value, err := repository.AppendMessage(t.Context(), Message{MessageID: "bucket-msg-" + strconv.FormatInt(sequence, 10), ConversationID: conversation.ConversationID, SenderUserID: "usr-a", RecipientUserID: "usr-b", Type: MessageText, Body: "bucket"})
		if err != nil || value.ServerSeq != sequence {
			t.Fatalf("append sequence=%d value=%+v err=%v", sequence, value, err)
		}
	}
	key := conversation.ConversationID
	if len(repository.buckets[key][0]) != int(MessagePartitionSize) || len(repository.buckets[key][1]) != 1 {
		t.Fatalf("message partitions=%d/%d", len(repository.buckets[key][0]), len(repository.buckets[key][1]))
	}
}

func TestMemoryRepositoryConcurrentClientMessageIsIdempotent(t *testing.T) {
	repository := NewMemoryRepository()
	conversation := Conversation{ConversationID: "cnv-idempotency", ParticipantKey: "usr-a:usr-b", ParticipantA: "usr-a", ParticipantB: "usr-b", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	if _, err := repository.GetOrCreateConversation(t.Context(), conversation); err != nil {
		t.Fatal(err)
	}
	const attempts = 32
	results := make(chan Message, attempts)
	var group sync.WaitGroup
	for index := 0; index < attempts; index++ {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			value, err := repository.AppendMessage(t.Context(), Message{MessageID: "retry-" + strconv.Itoa(index), ConversationID: conversation.ConversationID, SenderUserID: "usr-a", RecipientUserID: "usr-b", ClientMessageID: "same-client-id", Type: MessageText, Body: "once"})
			if err != nil {
				t.Errorf("append attempt=%d: %v", index, err)
				return
			}
			results <- value
		}(index)
	}
	group.Wait()
	close(results)
	for value := range results {
		if value.ServerSeq != 1 || value.MessageID == "" {
			t.Fatalf("idempotent result=%+v", value)
		}
	}
	page, err := repository.ListMessages(t.Context(), conversation.ConversationID, 0, 0, 10)
	if err != nil || len(page.Items) != 1 || page.Items[0].ServerSeq != 1 {
		t.Fatalf("idempotent history=%+v err=%v", page, err)
	}
}
