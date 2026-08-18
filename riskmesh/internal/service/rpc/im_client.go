package rpc

import (
	"context"
	"encoding/json"
	"time"

	imv1 "github.com/riskmesh/riskmesh/gen/im/v1"
	"github.com/riskmesh/riskmesh/internal/service/im"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type IMClient struct {
	conn   *grpc.ClientConn
	client imv1.IMServiceClient
}

func DialIM(ctx context.Context, address string) (*IMClient, error) {
	dialCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(dialCtx, address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		return nil, err
	}
	return &IMClient{conn: conn, client: imv1.NewIMServiceClient(conn)}, nil
}

func (c *IMClient) Close() error { return c.conn.Close() }

func (c *IMClient) GetOrCreateConversation(ctx context.Context, actorID, recipientID string) (im.Conversation, error) {
	response, err := c.client.GetOrCreateConversation(ctx, &imv1.GetOrCreateConversationRequest{ActorUserId: actorID, RecipientUserId: recipientID})
	if err != nil {
		return im.Conversation{}, err
	}
	return fromProtoConversation(response.GetConversation()), nil
}

func (c *IMClient) GetConversation(ctx context.Context, conversationID string) (im.Conversation, error) {
	response, err := c.client.GetConversation(ctx, &imv1.GetConversationRequest{ConversationId: conversationID})
	if err != nil {
		return im.Conversation{}, err
	}
	return fromProtoConversation(response.GetConversation()), nil
}

func (c *IMClient) ListConversations(ctx context.Context, actorID, cursor string, limit int) (im.ConversationPage, error) {
	response, err := c.client.ListConversations(ctx, &imv1.ListConversationsRequest{ActorUserId: actorID, Cursor: cursor, Limit: int32(limit)})
	if err != nil {
		return im.ConversationPage{}, err
	}
	items := make([]im.Conversation, 0, len(response.GetItems()))
	for _, value := range response.GetItems() {
		items = append(items, fromProtoConversation(value))
	}
	return im.ConversationPage{Items: items, NextCursor: response.GetNextCursor()}, nil
}

func (c *IMClient) ListMessages(ctx context.Context, actorID, conversationID string, beforeSeq, afterSeq int64, limit int) (im.MessagePage, error) {
	response, err := c.client.ListMessages(ctx, &imv1.ListMessagesRequest{ActorUserId: actorID, ConversationId: conversationID, BeforeSeq: beforeSeq, AfterSeq: afterSeq, Limit: int32(limit)})
	if err != nil {
		return im.MessagePage{}, err
	}
	items := make([]im.Message, 0, len(response.GetItems()))
	for _, value := range response.GetItems() {
		items = append(items, fromProtoMessage(value))
	}
	return im.MessagePage{Items: items, NextCursor: response.GetNextCursor()}, nil
}

func (c *IMClient) SendMessage(ctx context.Context, input im.SendMessageInput) (im.Message, error) {
	content, _ := json.Marshal(input.Content)
	mentions, _ := json.Marshal(input.Mentions)
	response, err := c.client.SendMessage(ctx, &imv1.SendMessageRequest{ActorUserId: input.SenderUserID, ConversationId: input.ConversationID, RecipientUserId: input.RecipientUserID, ClientMessageId: input.ClientMessageID, Type: string(input.Type), Category: string(input.Category), Body: input.Body, ContentJson: string(content), MentionsJson: string(mentions), ReplyToMessageId: input.ReplyToMessageID})
	if err != nil {
		return im.Message{}, err
	}
	return fromProtoMessage(response.GetMessage()), nil
}

func (c *IMClient) SendSystemNotice(ctx context.Context, input im.SendMessageInput) (im.Message, error) {
	content, _ := json.Marshal(input.Content)
	mentions, _ := json.Marshal(input.Mentions)
	response, err := c.client.SendSystemNotice(ctx, &imv1.SendSystemNoticeRequest{ActorUserId: input.SenderUserID, RecipientUserId: input.RecipientUserID, ClientMessageId: input.ClientMessageID, Type: string(input.Type), Body: input.Body, ContentJson: string(content), MentionsJson: string(mentions), ReplyToMessageId: input.ReplyToMessageID})
	if err != nil {
		return im.Message{}, err
	}
	return fromProtoMessage(response.GetMessage()), nil
}

func (c *IMClient) MarkRead(ctx context.Context, actorID, conversationID string, sequence int64) (im.ReadCursor, error) {
	response, err := c.client.MarkRead(ctx, &imv1.MarkReadRequest{ActorUserId: actorID, ConversationId: conversationID, Sequence: sequence})
	if err != nil {
		return im.ReadCursor{}, err
	}
	return fromProtoReadCursor(response.GetCursor()), nil
}

func (c *IMClient) RetractMessage(ctx context.Context, actorID, conversationID, messageID string) (im.Message, error) {
	response, err := c.client.RetractMessage(ctx, &imv1.RetractMessageRequest{ActorUserId: actorID, ConversationId: conversationID, MessageId: messageID})
	if err != nil {
		return im.Message{}, err
	}
	return fromProtoMessage(response.GetMessage()), nil
}

func fromProtoConversation(value *imv1.Conversation) im.Conversation {
	if value == nil {
		return im.Conversation{}
	}
	result := im.Conversation{
		ConversationID:     value.GetConversationId(),
		Kind:               im.ConversationKind(value.GetKind()),
		GroupID:            value.GetGroupId(),
		GroupName:          value.GetGroupName(),
		MemberCount:        int(value.GetMemberCount()),
		ParticipantIDs:     append([]string(nil), value.GetParticipantIds()...),
		ParticipantA:       value.GetParticipantA(),
		ParticipantB:       value.GetParticipantB(),
		LastMessageSeq:     value.GetLastMessageSeq(),
		UnreadCount:        int(value.GetUnreadCount()),
		LastMessagePreview: value.GetLastMessagePreview(),
		LastMessageType:    im.MessageType(value.GetLastMessageType()),
		LastMessageDeleted: value.GetLastMessageDeleted(),
	}
	if value.GetCreatedAt() != nil {
		result.CreatedAt = value.GetCreatedAt().AsTime()
	}
	if value.GetUpdatedAt() != nil {
		result.UpdatedAt = value.GetUpdatedAt().AsTime()
	}
	if value.GetLastMessageAt() != nil {
		result.LastMessageAt = value.GetLastMessageAt().AsTime()
	}
	return result
}

func fromProtoMessage(value *imv1.Message) im.Message {
	if value == nil {
		return im.Message{}
	}
	result := im.Message{MessageID: value.GetMessageId(), ConversationID: value.GetConversationId(), GroupID: value.GetGroupId(), AudienceUserIDs: append([]string(nil), value.GetAudienceUserIds()...), ServerSeq: value.GetServerSeq(), SenderUserID: value.GetSenderUserId(), RecipientUserID: value.GetRecipientUserId(), ClientMessageID: value.GetClientMessageId(), Type: im.MessageType(value.GetType()), Category: im.MessageCategory(value.GetCategory()), Body: value.GetBody(), ReplyToMessageID: value.GetReplyToMessageId(), Deleted: value.GetDeleted(), Read: value.GetRead(), Status: im.MessageStatus(value.GetStatus()), RetractedBy: value.GetRetractedBy()}
	if value.GetContentJson() != "" {
		_ = json.Unmarshal([]byte(value.GetContentJson()), &result.Content)
	}
	if value.GetMentionsJson() != "" {
		_ = json.Unmarshal([]byte(value.GetMentionsJson()), &result.Mentions)
	}
	if value.GetCreatedAt() != nil {
		result.CreatedAt = value.GetCreatedAt().AsTime()
	}
	if value.GetUpdatedAt() != nil {
		result.UpdatedAt = value.GetUpdatedAt().AsTime()
	}
	if value.GetRetractedAt() != nil {
		retractedAt := value.GetRetractedAt().AsTime()
		result.RetractedAt = &retractedAt
	}
	return result
}

func fromProtoReadCursor(value *imv1.ReadCursor) im.ReadCursor {
	if value == nil {
		return im.ReadCursor{}
	}
	result := im.ReadCursor{ConversationID: value.GetConversationId(), UserID: value.GetUserId(), LastReadSeq: value.GetLastReadSeq()}
	if value.GetUpdatedAt() != nil {
		result.UpdatedAt = value.GetUpdatedAt().AsTime()
	}
	return result
}
