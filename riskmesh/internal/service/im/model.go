package im

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/riskmesh/riskmesh/internal/service/user"
)

type MessageMention struct {
	UserID      string `json:"userId" bson:"userId"`
	DisplayName string `json:"displayName,omitempty" bson:"displayName,omitempty"`
	Start       int    `json:"start" bson:"start"`
	Length      int    `json:"length" bson:"length"`
}

type MessageQuoteContent struct {
	MessageID    string `json:"messageId" bson:"messageId"`
	SenderUserID string `json:"senderUserId,omitempty" bson:"senderUserId,omitempty"`
	Preview      string `json:"preview,omitempty" bson:"preview,omitempty"`
}

type MessageNotification struct {
	Kind  string            `json:"kind" bson:"kind"`
	Title string            `json:"title,omitempty" bson:"title,omitempty"`
	Body  string            `json:"body,omitempty" bson:"body,omitempty"`
	Data  map[string]string `json:"data,omitempty" bson:"data,omitempty"`
}

// MessageContent is the normalized content envelope shared by HTTP, WebSocket,
// Kafka and gRPC. Only fields relevant to the message type are populated.
type MessageContent struct {
	Text         string               `json:"text,omitempty" bson:"text,omitempty"`
	URL          string               `json:"url,omitempty" bson:"url,omitempty"`
	ThumbnailURL string               `json:"thumbnailUrl,omitempty" bson:"thumbnailUrl,omitempty"`
	MIMEType     string               `json:"mimeType,omitempty" bson:"mimeType,omitempty"`
	DurationMS   int64                `json:"durationMs,omitempty" bson:"durationMs,omitempty"`
	SizeBytes    int64                `json:"sizeBytes,omitempty" bson:"sizeBytes,omitempty"`
	Width        int                  `json:"width,omitempty" bson:"width,omitempty"`
	Height       int                  `json:"height,omitempty" bson:"height,omitempty"`
	HTML         string               `json:"html,omitempty" bson:"html,omitempty"`
	Quote        *MessageQuoteContent `json:"quote,omitempty" bson:"quote,omitempty"`
	Notification *MessageNotification `json:"notification,omitempty" bson:"notification,omitempty"`
}

type ConversationKind string

const (
	ConversationDirect ConversationKind = "DIRECT"
	ConversationGroup  ConversationKind = "GROUP"
)

type Group struct {
	GroupID            string    `json:"groupId" bson:"groupId"`
	Name               string    `json:"name" bson:"name"`
	Description        string    `json:"description,omitempty" bson:"description,omitempty"`
	OwnerUserID        string    `json:"ownerUserId" bson:"ownerUserId"`
	AvatarURL          string    `json:"avatarUrl,omitempty" bson:"avatarUrl,omitempty"`
	Announcement       string    `json:"announcement,omitempty" bson:"announcement,omitempty"`
	MemberCount        int       `json:"memberCount" bson:"memberCount"`
	LastMessagePreview string    `json:"lastMessagePreview,omitempty" bson:"lastMessagePreview,omitempty"`
	LastMessageAt      time.Time `json:"lastMessageAt,omitempty" bson:"lastMessageAt,omitempty"`
	CreatedAt          time.Time `json:"createdAt" bson:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt" bson:"updatedAt"`
}

type GroupMember struct {
	GroupID   string    `json:"groupId" bson:"groupId"`
	UserID    string    `json:"userId" bson:"userId"`
	Role      string    `json:"role" bson:"role"`
	JoinedAt  time.Time `json:"joinedAt" bson:"joinedAt"`
	UpdatedAt time.Time `json:"updatedAt" bson:"updatedAt"`
}

type GroupPage struct {
	Items      []Group `json:"items"`
	NextCursor string  `json:"nextCursor,omitempty"`
}

type GroupDetail struct {
	Group   Group         `json:"group"`
	Members []GroupMember `json:"members"`
}

type CreateGroupInput struct {
	Name        string
	Description string
	MemberIDs   []string
}

type UpdateGroupInput struct {
	GroupID      string
	Name         *string
	Description  *string
	Announcement *string
	AvatarURL    *string
}

type Conversation struct {
	ConversationID string           `json:"conversationId" bson:"conversationId"`
	Kind           ConversationKind `json:"kind" bson:"kind"`
	GroupID        string           `json:"groupId,omitempty" bson:"groupId,omitempty"`
	GroupName      string           `json:"groupName,omitempty" bson:"groupName,omitempty"`
	MemberCount    int              `json:"memberCount,omitempty" bson:"memberCount,omitempty"`
	ParticipantIDs []string         `json:"participantIds,omitempty" bson:"participantIds,omitempty"`
	ParticipantKey string           `json:"participantKey" bson:"participantKey"`
	ParticipantA   string           `json:"participantA" bson:"participantA"`
	ParticipantB   string           `json:"participantB" bson:"participantB"`
	LastMessageSeq int64            `json:"lastMessageSeq" bson:"lastMessageSeq"`
	LastMessageAt  time.Time        `json:"lastMessageAt,omitempty" bson:"lastMessageAt,omitempty"`
	// LastMessagePreview is deliberately bounded metadata. The message body
	// remains in message buckets; conversation list queries must never load it.
	LastMessagePreview string      `json:"lastMessagePreview,omitempty" bson:"lastMessagePreview,omitempty"`
	LastMessageType    MessageType `json:"lastMessageType,omitempty" bson:"lastMessageType,omitempty"`
	LastMessageDeleted bool        `json:"lastMessageDeleted,omitempty" bson:"lastMessageDeleted,omitempty"`
	// UnreadCount is calculated for the requesting user and is never persisted
	// on the shared conversation document.
	UnreadCount int `json:"unreadCount" bson:"-"`
	// PeerReadSeq is a transport projection used by active sync clients. It is
	// not persisted and is currently populated only where a read projection is
	// requested.
	PeerReadSeq int64     `json:"peerReadSeq,omitempty" bson:"-"`
	CreatedAt   time.Time `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt" bson:"updatedAt"`
	// Messages is retained only so the startup migration can decode the
	// previous unbounded-array schema. New writes never populate this field.
	Messages []Message `json:"-" bson:"messages,omitempty"`
}

// 32 keeps the worst-case rich-text bucket comfortably below MongoDB's 16 MB
// document limit while keeping history reads bounded. The partition is by
// sequence, so changing this value only affects new deployments/migrations.
const MessagePartitionSize int64 = 32

type MessageBucket struct {
	BucketKey      string    `json:"-" bson:"_id"`
	ConversationID string    `json:"conversationId" bson:"conversationId"`
	BucketNo       int64     `json:"bucketNo" bson:"bucketNo"`
	FirstSeq       int64     `json:"firstSeq" bson:"firstSeq"`
	LastSeq        int64     `json:"lastSeq" bson:"lastSeq"`
	Messages       []Message `json:"-" bson:"messages"`
	CreatedAt      time.Time `json:"createdAt" bson:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt" bson:"updatedAt"`
}

type MessageIdempotency struct {
	Key             string    `json:"-" bson:"_id"`
	ConversationID  string    `json:"conversationId" bson:"conversationId"`
	ClientMessageID string    `json:"clientMessageId" bson:"clientMessageId"`
	MessageID       string    `json:"messageId" bson:"messageId"`
	ServerSeq       int64     `json:"serverSeq" bson:"serverSeq"`
	BucketNo        int64     `json:"bucketNo" bson:"bucketNo"`
	CreatedAt       time.Time `json:"createdAt" bson:"createdAt"`
}

type Message struct {
	MessageID        string           `json:"messageId" bson:"messageId"`
	ConversationID   string           `json:"conversationId" bson:"conversationId"`
	GroupID          string           `json:"groupId,omitempty" bson:"groupId,omitempty"`
	ServerSeq        int64            `json:"serverSeq" bson:"serverSeq"`
	SenderUserID     string           `json:"senderUserId" bson:"senderUserId"`
	RecipientUserID  string           `json:"recipientUserId" bson:"recipientUserId"`
	ClientMessageID  string           `json:"clientMessageId,omitempty" bson:"clientMessageId,omitempty"`
	Type             MessageType      `json:"type" bson:"type"`
	Category         MessageCategory  `json:"category" bson:"category"`
	Body             string           `json:"body,omitempty" bson:"body,omitempty"`
	Content          MessageContent   `json:"content,omitempty" bson:"content,omitempty"`
	Mentions         []MessageMention `json:"mentions,omitempty" bson:"mentions,omitempty"`
	ReplyToMessageID string           `json:"replyToMessageId,omitempty" bson:"replyToMessageId,omitempty"`
	Status           MessageStatus    `json:"status" bson:"status"`
	CreatedAt        time.Time        `json:"createdAt" bson:"createdAt"`
	UpdatedAt        time.Time        `json:"updatedAt" bson:"updatedAt"`
	Deleted          bool             `json:"deleted" bson:"deleted"`
	RetractedBy      string           `json:"retractedBy,omitempty" bson:"retractedBy,omitempty"`
	RetractedAt      *time.Time       `json:"retractedAt,omitempty" bson:"retractedAt,omitempty"`
	Read             bool             `json:"read" bson:"-"`
	AudienceUserIDs  []string         `json:"audienceUserIds,omitempty" bson:"-"`
}

type ReadCursor struct {
	ConversationID string    `json:"conversationId" bson:"conversationId"`
	UserID         string    `json:"userId" bson:"userId"`
	LastReadSeq    int64     `json:"lastReadSeq" bson:"lastReadSeq"`
	UpdatedAt      time.Time `json:"updatedAt" bson:"updatedAt"`
}

type ConversationPage struct {
	Items      []Conversation `json:"items"`
	NextCursor string         `json:"nextCursor,omitempty"`
}

// ConversationUpdatePage is an ordered, pull-based change feed. An empty
// cursor bootstraps at the current end of the feed; subsequent calls return
// only conversations updated after the supplied cursor.
type ConversationUpdatePage struct {
	Items      []Conversation `json:"items"`
	NextCursor string         `json:"nextCursor,omitempty"`
	HasMore    bool           `json:"hasMore,omitempty"`
}

type MessagePage struct {
	Items      []Message `json:"items"`
	NextCursor string    `json:"nextCursor,omitempty"`
}

type SendMessageInput struct {
	ConversationID   string           `json:"conversationId,omitempty"`
	GroupID          string           `json:"groupId,omitempty"`
	SenderUserID     string           `json:"senderUserId"`
	RecipientUserID  string           `json:"recipientUserId,omitempty"`
	ClientMessageID  string           `json:"clientMessageId,omitempty"`
	Type             MessageType      `json:"type"`
	Category         MessageCategory  `json:"category,omitempty"`
	Body             string           `json:"body,omitempty"`
	Content          MessageContent   `json:"content,omitempty"`
	Mentions         []MessageMention `json:"mentions,omitempty"`
	ReplyToMessageID string           `json:"replyToMessageId,omitempty"`
}

type SendMessageCommand struct {
	RequestID string           `json:"requestId"`
	Input     SendMessageInput `json:"input"`
}

type MarkReadCommand struct {
	RequestID      string `json:"requestId"`
	ConversationID string `json:"conversationId"`
	UserID         string `json:"userId"`
	Sequence       int64  `json:"sequence"`
}

type RetractMessageCommand struct {
	RequestID       string `json:"requestId"`
	ConversationID  string `json:"conversationId"`
	UserID          string `json:"userId"`
	MessageID       string `json:"messageId"`
	ClientMessageID string `json:"clientMessageId,omitempty"`
}

type MessageRejected struct {
	RequestID       string `json:"requestId"`
	ConversationID  string `json:"conversationId,omitempty"`
	UserID          string `json:"userId"`
	ClientMessageID string `json:"clientMessageId,omitempty"`
	MessageID       string `json:"messageId,omitempty"`
	Code            string `json:"code"`
	Message         string `json:"message"`
}

type CreateConversationInput struct {
	ParticipantA string
	ParticipantB string
}

type Repository interface {
	GetOrCreateConversation(context.Context, Conversation) (Conversation, error)
	GetConversation(context.Context, string) (Conversation, error)
	ListConversations(context.Context, string, string, int) (ConversationPage, error)
	ListConversationUpdates(context.Context, string, string, int) (ConversationPage, error)
	AppendMessage(context.Context, Message) (Message, error)
	GetMessage(context.Context, string, string) (Message, error)
	RetractMessage(context.Context, string, string, string, time.Time) (Message, error)
	ListMessages(context.Context, string, int64, int64, int) (MessagePage, error)
	CountUnreadMessages(context.Context, string, string, int64) (int, error)
	MarkRead(context.Context, ReadCursor) (ReadCursor, error)
	GetReadCursor(context.Context, string, string) (ReadCursor, error)
	MaxReadSequence(context.Context, string, string) (int64, error)
	Ping(context.Context) error
	Close(context.Context) error
}

type GroupRepository interface {
	CreateGroup(context.Context, Group, []GroupMember) error
	GetGroup(context.Context, string) (Group, error)
	UpdateGroup(context.Context, Group) error
	ListGroups(context.Context, string, string, int) (GroupPage, error)
	ListGroupUpdates(context.Context, string, string, int) (GroupPage, error)
	ListGroupMembers(context.Context, string) ([]GroupMember, error)
	AddGroupMembers(context.Context, string, []GroupMember) error
	RemoveGroupMember(context.Context, string, string) error
}

type UserDirectory interface {
	Get(context.Context, string) (user.User, error)
	CanMessage(context.Context, string, string) (bool, error)
	CheckPermission(context.Context, string, user.Permission) (bool, error)
}

var (
	ErrConversationNotFound = errors.New("conversation not found")
	ErrMessageNotFound      = errors.New("message not found")
	ErrInvalidConversation  = errors.New("invalid conversation")
	ErrInvalidMessage       = errors.New("invalid message")
	ErrMessageTooLarge      = errors.New("message body is too large")
	ErrConversationAccess   = errors.New("conversation access denied")
	ErrDuplicateMessage     = errors.New("duplicate message")
	ErrGroupNotFound        = errors.New("group not found")
	ErrGroupAlreadyExists   = errors.New("group already exists")
	ErrGroupAccess          = errors.New("group access denied")
	ErrInvalidGroup         = errors.New("invalid group")
	ErrGroupMemberExists    = errors.New("group member already exists")
	ErrGroupOwnerRequired   = errors.New("group owner permission required")
)

func (g Group) Validate() error {
	if strings.TrimSpace(g.GroupID) == "" || strings.TrimSpace(g.Name) == "" || strings.TrimSpace(g.OwnerUserID) == "" || g.MemberCount < 1 {
		return ErrInvalidGroup
	}
	return nil
}

func NewGroupConversation(group Group, members []GroupMember, now time.Time) Conversation {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	ids := make([]string, 0, len(members))
	for _, member := range members {
		ids = append(ids, member.UserID)
	}
	sort.Strings(ids)
	return Conversation{ConversationID: "gcnv_" + group.GroupID, Kind: ConversationGroup, GroupID: group.GroupID, GroupName: group.Name, MemberCount: group.MemberCount, ParticipantKey: "group:" + group.GroupID, ParticipantIDs: ids, LastMessagePreview: group.LastMessagePreview, LastMessageAt: group.LastMessageAt, CreatedAt: now, UpdatedAt: group.UpdatedAt}
}

func NewConversation(participantA, participantB string, now time.Time) (Conversation, error) {
	a, b, key, err := CanonicalParticipants(participantA, participantB)
	if err != nil {
		return Conversation{}, err
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	return Conversation{ConversationID: "cnv_" + uuid.NewString(), Kind: ConversationDirect, ParticipantKey: key, ParticipantA: a, ParticipantB: b, CreatedAt: now, UpdatedAt: now}, nil
}

func CanonicalParticipants(participantA, participantB string) (string, string, string, error) {
	participantA = strings.TrimSpace(participantA)
	participantB = strings.TrimSpace(participantB)
	if participantA == "" || participantB == "" || participantA == participantB {
		return "", "", "", ErrInvalidConversation
	}
	participants := []string{participantA, participantB}
	sort.Strings(participants)
	return participants[0], participants[1], participants[0] + ":" + participants[1], nil
}

func (c Conversation) HasParticipant(userID string) bool {
	if userID == "" {
		return false
	}
	if c.Kind == ConversationGroup {
		for _, memberID := range c.ParticipantIDs {
			if memberID == userID {
				return true
			}
		}
		return false
	}
	return c.ParticipantA == userID || c.ParticipantB == userID
}

func (m Message) Validate() error {
	if m.MessageID == "" || m.ConversationID == "" || m.SenderUserID == "" || m.Type == "" || (m.RecipientUserID == "" && m.GroupID == "") || (m.RecipientUserID != "" && m.SenderUserID == m.RecipientUserID) {
		return ErrInvalidMessage
	}
	if !m.Type.IsValid() {
		return ErrInvalidMessage
	}
	if m.Status != "" && m.Status != MessageStatusSent && m.Status != MessageStatusRetracted {
		return ErrInvalidMessage
	}
	category := m.Category
	if category == "" {
		category = m.Type.Category()
	}
	if category != MessageCategoryNormal && category != MessageCategoryNotification {
		return ErrInvalidMessage
	}
	if m.Type.IsNotification() {
		if category != MessageCategoryNotification || (m.Content.Notification == nil && strings.TrimSpace(m.Body) == "") {
			return ErrInvalidMessage
		}
		if m.Content.Notification != nil && strings.TrimSpace(m.Content.Notification.Kind) == "" {
			return ErrInvalidMessage
		}
	} else {
		if category != MessageCategoryNormal {
			return ErrInvalidMessage
		}
		switch m.Type {
		case MessageText:
			if strings.TrimSpace(m.Body) == "" && strings.TrimSpace(m.Content.Text) == "" {
				return ErrInvalidMessage
			}
		case MessageVoice, MessageImage, MessageVideo:
			if !validMessageURL(m.Content.URL) || (m.Content.ThumbnailURL != "" && !validMessageURL(m.Content.ThumbnailURL)) {
				return ErrInvalidMessage
			}
		case MessageRichText:
			if strings.TrimSpace(m.Content.HTML) == "" && strings.TrimSpace(m.Content.Text) == "" {
				return ErrInvalidMessage
			}
		case MessageQuote:
			if m.Content.Quote == nil || strings.TrimSpace(m.Content.Quote.MessageID) == "" {
				return ErrInvalidMessage
			}
		default:
			return ErrInvalidMessage
		}
	}
	body := m.Body
	if body == "" {
		body = m.Content.Text
	}
	if len([]byte(body)) > MaxMessageBodyBytes || len([]byte(m.Content.HTML)) > MaxRichTextBytes {
		return ErrMessageTooLarge
	}
	if m.Content.DurationMS < 0 || m.Content.SizeBytes < 0 || m.Content.Width < 0 || m.Content.Height < 0 {
		return ErrInvalidMessage
	}
	if len(m.Mentions) > MaxMessageMentions {
		return ErrInvalidMessage
	}
	mentionText := body
	if mentionText == "" {
		mentionText = m.Content.Text
	}
	mentionTextLength := utf8.RuneCountInString(mentionText)
	for _, mention := range m.Mentions {
		if strings.TrimSpace(mention.UserID) == "" || mention.Start < 0 || mention.Length <= 0 {
			return ErrInvalidMessage
		}
		if mentionTextLength > 0 && (mention.Start > mentionTextLength || mention.Length > mentionTextLength-mention.Start) {
			return ErrInvalidMessage
		}
	}
	return nil
}

func (m *Message) NormalizeForStorage() {
	if m.Category == "" {
		m.Category = m.Type.Category()
	}
	if m.Status == "" {
		m.Status = MessageStatusSent
	}
	if m.Type.IsNotification() && m.Content.Notification != nil && m.Body == "" {
		m.Body = strings.TrimSpace(m.Content.Notification.Body)
	}
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = m.CreatedAt
	}
}

func (m Message) EffectiveStatus() MessageStatus {
	if m.Status == MessageStatusRetracted || m.Deleted {
		return MessageStatusRetracted
	}
	if m.Read {
		return MessageStatusRead
	}
	if m.Status == "" {
		return MessageStatusSent
	}
	return m.Status
}

func messagePartitionNumber(serverSeq int64) int64 {
	if serverSeq <= 0 {
		return 0
	}
	return (serverSeq - 1) / MessagePartitionSize
}

func messagePartitionKey(conversationID string, bucketNo int64) string {
	return fmt.Sprintf("%s:%d", conversationID, bucketNo)
}

const maxConversationPreviewRunes = 200

func messagePreview(value Message) string {
	if value.Status == MessageStatusRetracted || value.Deleted {
		return "消息已撤回"
	}
	preview := value.Body
	if preview == "" {
		preview = value.Content.Text
	}
	if preview == "" {
		preview = value.Content.HTML
	}
	if preview == "" {
		switch value.Type {
		case MessageImage:
			preview = "[图片]"
		case MessageVoice:
			preview = "[语音]"
		case MessageVideo:
			preview = "[视频]"
		case MessageQuote:
			preview = "[引用]"
		default:
			preview = "[消息]"
		}
	}
	preview = strings.Join(strings.Fields(preview), " ")
	runes := []rune(preview)
	if len(runes) > maxConversationPreviewRunes {
		return string(runes[:maxConversationPreviewRunes]) + "…"
	}
	return preview
}

func messageIdempotencyKey(conversationID, clientMessageID string) string {
	return fmt.Sprintf("%s:%s", conversationID, clientMessageID)
}

func NormalizeSendMessageInput(input SendMessageInput) SendMessageInput {
	input.ConversationID = strings.TrimSpace(input.ConversationID)
	input.SenderUserID = strings.TrimSpace(input.SenderUserID)
	input.RecipientUserID = strings.TrimSpace(input.RecipientUserID)
	input.ClientMessageID = strings.TrimSpace(input.ClientMessageID)
	input.ReplyToMessageID = strings.TrimSpace(input.ReplyToMessageID)
	input.Category = MessageCategory(strings.ToUpper(strings.TrimSpace(string(input.Category))))
	input.Body = strings.TrimSpace(input.Body)
	input.Content.Text = strings.TrimSpace(input.Content.Text)
	input.Content.URL = strings.TrimSpace(input.Content.URL)
	input.Content.ThumbnailURL = strings.TrimSpace(input.Content.ThumbnailURL)
	input.Content.HTML = strings.TrimSpace(input.Content.HTML)
	input.Content.MIMEType = strings.TrimSpace(input.Content.MIMEType)
	input.Content.Quote = normalizeQuoteContent(input.Content.Quote)
	input.Content.Notification = normalizeNotification(input.Content.Notification)
	if input.Type == "" {
		input.Type = MessageText
	} else if parsedType, err := ParseMessageType(string(input.Type)); err == nil {
		input.Type = parsedType
	}
	if input.Category == "" {
		input.Category = input.Type.Category()
	}
	if input.Body == "" {
		input.Body = input.Content.Text
	}
	if input.Content.Text == "" {
		input.Content.Text = input.Body
	}
	if input.Type.IsNotification() {
		if input.Content.Notification == nil {
			input.Content.Notification = &MessageNotification{Kind: string(input.Type), Body: input.Body}
		} else if input.Content.Notification.Kind == "" {
			input.Content.Notification.Kind = string(input.Type)
		}
		if input.Body == "" {
			input.Body = input.Content.Notification.Body
		}
	}
	if input.Type == MessageQuote && input.ReplyToMessageID == "" && input.Content.Quote != nil {
		input.ReplyToMessageID = input.Content.Quote.MessageID
	}
	return input
}

func validMessageURL(value string) bool {
	if len([]byte(strings.TrimSpace(value))) > MaxMessageURLBytes {
		return false
	}
	parsed, err := url.Parse(strings.TrimSpace(value))
	if err != nil || parsed.Host == "" {
		return false
	}
	scheme := strings.ToLower(parsed.Scheme)
	return scheme == "http" || scheme == "https"
}

func normalizeQuoteContent(value *MessageQuoteContent) *MessageQuoteContent {
	if value == nil {
		return nil
	}
	copyValue := *value
	copyValue.MessageID = strings.TrimSpace(copyValue.MessageID)
	copyValue.SenderUserID = strings.TrimSpace(copyValue.SenderUserID)
	copyValue.Preview = strings.TrimSpace(copyValue.Preview)
	return &copyValue
}

func normalizeNotification(value *MessageNotification) *MessageNotification {
	if value == nil {
		return nil
	}
	copyValue := *value
	copyValue.Kind = strings.TrimSpace(copyValue.Kind)
	copyValue.Title = strings.TrimSpace(copyValue.Title)
	copyValue.Body = strings.TrimSpace(copyValue.Body)
	return &copyValue
}

type cursor struct {
	Time time.Time `json:"time"`
	ID   string    `json:"id"`
}

func encodeCursor(value cursor) string {
	data, _ := json.Marshal(value)
	return base64.RawURLEncoding.EncodeToString(data)
}

func decodeCursor(value string) (cursor, error) {
	data, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return cursor{}, ErrInvalidConversation
	}
	var result cursor
	if err := json.Unmarshal(data, &result); err != nil || result.ID == "" || result.Time.IsZero() {
		return cursor{}, ErrInvalidConversation
	}
	return result, nil
}

func conversationDigest(a, b string) string {
	value := sha256.Sum256([]byte(fmt.Sprintf("%s:%s", a, b)))
	return fmt.Sprintf("%x", value[:])
}
