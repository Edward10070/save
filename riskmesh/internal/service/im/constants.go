package im

const (
	// Canonical message types shared by HTTP, WebSocket, Kafka and gRPC.
	MessageText                       MessageType = "TEXT"
	MessageVoice                      MessageType = "VOICE"
	MessageImage                      MessageType = "IMAGE"
	MessageVideo                      MessageType = "VIDEO"
	MessageRichText                   MessageType = "RICH_TEXT"
	MessageQuote                      MessageType = "QUOTE"
	MessageSystemNotice               MessageType = "SYSTEM_NOTICE"
	MessageNotificationFriendRequest  MessageType = "FRIEND_REQUEST"
	MessageNotificationFriendAccepted MessageType = "FRIEND_ACCEPTED"
	MessageNotificationSystem         MessageType = "SYSTEM_NOTIFICATION"

	MessageCategoryNormal       MessageCategory = "NORMAL"
	MessageCategoryNotification MessageCategory = "NOTIFICATION"

	MessageStatusSent      MessageStatus = "SENT"
	MessageStatusRead      MessageStatus = "READ"
	MessageStatusRetracted MessageStatus = "RETRACTED"

	EventsTopic   = "im.events"
	CommandsTopic = "im.commands"

	EventMessageSent      = "IMMessageSent"
	EventMessageRejected  = "IMMessageRejected"
	EventMessageRetracted = "IMMessageRetracted"
	EventReadUpdated      = "IMReadUpdated"

	CommandSendMessage = "IMSendMessageRequested"
	CommandMarkRead    = "IMMarkReadRequested"
	CommandRetract     = "IMRetractMessageRequested"

	WebSocketReadType      = "READ"
	WebSocketPresenceType  = "PRESENCE"
	WebSocketRetractType   = "RETRACT"
	WebSocketMessageAlias  = "MESSAGE"
	WebSocketFrameAccepted = "accepted"
	WebSocketFrameError    = "error"
	WebSocketFrameHistory  = "history"
	WebSocketFrameMessage  = "message"
	// Group messages use a lightweight WebSocket invalidation. Clients pull
	// durable messages by sequence instead of receiving the full payload.
	WebSocketFrameRead      = "read"
	WebSocketFramePresence  = "presence"
	WebSocketFrameRetracted = "message_retracted"

	MessageErrorPermissionDenied = "permission_denied"
	MessageErrorNotFound         = "not_found"
	MessageErrorTooLarge         = "message_too_large"
	MessageErrorInvalid          = "invalid_message"

	DefaultIMPageLimit       = 50
	MaxIMPageLimit           = 100
	MaxMessageBodyBytes      = 64 * 1024
	MaxRichTextBytes         = 256 * 1024
	MaxMessageURLBytes       = 8 * 1024
	MaxMessageMentions       = 100
	WebSocketClientQueueSize = 256
)
