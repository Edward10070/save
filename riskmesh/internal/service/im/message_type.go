package im

import "strings"

type MessageType string

type MessageCategory string

type MessageStatus string

// IsValid is the single whitelist for message types. Transport adapters should
// call ParseMessageType before constructing SendMessageInput; Message.Validate
// calls it again at the service boundary as a defense in depth check.
func (value MessageType) IsValid() bool {
	switch value {
	case MessageText, MessageVoice, MessageImage, MessageVideo, MessageRichText, MessageQuote,
		MessageSystemNotice, MessageNotificationFriendRequest, MessageNotificationFriendAccepted, MessageNotificationSystem:
		return true
	default:
		return false
	}
}

func (value MessageType) IsNotification() bool {
	switch value {
	case MessageSystemNotice, MessageNotificationFriendRequest, MessageNotificationFriendAccepted, MessageNotificationSystem:
		return true
	default:
		return false
	}
}

func (value MessageType) Category() MessageCategory {
	if value.IsNotification() {
		return MessageCategoryNotification
	}
	if value.IsValid() {
		return MessageCategoryNormal
	}
	return ""
}

// ParseMessageType normalizes transport input and rejects unknown types before
// the message reaches Kafka or the repository. MESSAGE is retained as a
// backwards-compatible alias for TEXT; READ is a WebSocket control frame and
// must be handled by the gateway, not as a persisted message.
func ParseMessageType(value string) (MessageType, error) {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	if normalized == "" || normalized == WebSocketMessageAlias {
		return MessageText, nil
	}
	parsed := MessageType(normalized)
	if !parsed.IsValid() {
		return "", ErrInvalidMessage
	}
	return parsed, nil
}
