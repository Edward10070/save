package im

import (
	"encoding/json"
	"testing"

	"github.com/riskmesh/riskmesh/internal/service/user"
	"github.com/riskmesh/riskmesh/pkg/events"
)

func TestKafkaCommandHandlesEveryMessageType(t *testing.T) {
	publisher := &capturePublisher{}
	directory := newFakeDirectory(fakeUser("usr_alice", user.AccountNormal), fakeUser("usr_bob", user.AccountNormal), fakeUser("usr_system", user.AccountSystem))
	service := NewService(NewMemoryRepository(), directory, publisher, nil)
	conversation, err := service.GetOrCreateConversation(t.Context(), "usr_alice", "usr_bob")
	if err != nil {
		t.Fatal(err)
	}
	var quoteTarget string
	messageCount := 0
	for index, testCase := range qualityNormalMessageCases() {
		input := testCase.build(quoteTarget)
		input.ConversationID = conversation.ConversationID
		input.SenderUserID = "usr_alice"
		input.RecipientUserID = "usr_bob"
		input.ClientMessageID = "kafka-quality-" + string(rune('a'+index))
		command, err := events.New(CommandSendMessage, "im-gateway", conversation.ConversationID, SendMessageCommand{RequestID: "kafka-request-" + string(rune('a'+index)), Input: input})
		if err != nil {
			t.Fatal(err)
		}
		before := len(publisher.snapshot())
		if err := service.HandleCommand(t.Context(), command); err != nil {
			t.Fatalf("handle %s: %v", testCase.typeValue, err)
		}
		value, ok := lastPublishedMessage(publisher, before)
		if !ok || value.Type != testCase.typeValue || value.ServerSeq != int64(index+1) || value.Category != MessageCategoryNormal {
			t.Fatalf("kafka %s value=%+v ok=%v", testCase.typeValue, value, ok)
		}
		if testCase.typeValue == MessageText {
			quoteTarget = value.MessageID
		}
		messageCount++
	}
	for index, typeValue := range qualityNotificationTypes() {
		command, err := events.New(CommandSendMessage, "risk-service", "usr_alice", SendMessageCommand{RequestID: "kafka-notice-" + string(rune('a'+index)), Input: SendMessageInput{SenderUserID: "usr_system", RecipientUserID: "usr_alice", ClientMessageID: "kafka-notice-client-" + string(rune('a'+index)), Type: typeValue, Content: MessageContent{Notification: &MessageNotification{Kind: "kafka." + string(typeValue), Body: "event notification"}}}})
		if err != nil {
			t.Fatal(err)
		}
		before := len(publisher.snapshot())
		if err := service.HandleCommand(t.Context(), command); err != nil {
			t.Fatalf("handle notification %s: %v", typeValue, err)
		}
		value, ok := lastPublishedMessage(publisher, before)
		if !ok || value.Type != typeValue || value.ServerSeq != int64(index+1) || value.Category != MessageCategoryNotification || value.Content.Notification == nil {
			t.Fatalf("kafka notification %s value=%+v ok=%v", typeValue, value, ok)
		}
		messageCount++
	}
	if messageCount != len(qualityNormalMessageCases())+len(qualityNotificationTypes()) {
		t.Fatalf("published message count=%d", messageCount)
	}
}

func lastPublishedMessage(publisher *capturePublisher, after int) (Message, bool) {
	items := publisher.snapshot()
	for index := len(items) - 1; index >= after; index-- {
		if items[index].event.EventType != EventMessageSent {
			continue
		}
		var value Message
		if json.Unmarshal(items[index].event.Payload, &value) == nil {
			return value, true
		}
	}
	return Message{}, false
}
