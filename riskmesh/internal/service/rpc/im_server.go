package rpc

import (
	"context"
	"encoding/json"
	"errors"

	imv1 "github.com/riskmesh/riskmesh/gen/im/v1"
	"github.com/riskmesh/riskmesh/internal/service/im"
	"github.com/riskmesh/riskmesh/internal/service/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type IMServer struct {
	imv1.UnimplementedIMServiceServer
	service *im.Service
}

func NewIMServer(service *im.Service) *IMServer { return &IMServer{service: service} }

func (s *IMServer) GetOrCreateConversation(ctx context.Context, request *imv1.GetOrCreateConversationRequest) (*imv1.GetOrCreateConversationResponse, error) {
	value, err := s.service.GetOrCreateConversation(ctx, request.GetActorUserId(), request.GetRecipientUserId())
	if err != nil {
		return nil, imStatus(err)
	}
	return &imv1.GetOrCreateConversationResponse{Conversation: toProtoConversation(value)}, nil
}

func (s *IMServer) GetConversation(ctx context.Context, request *imv1.GetConversationRequest) (*imv1.GetConversationResponse, error) {
	value, err := s.service.GetConversation(ctx, request.GetConversationId())
	if err != nil {
		return nil, err
	}
	return &imv1.GetConversationResponse{Conversation: toProtoConversation(value)}, nil
}

func (s *IMServer) ListConversations(ctx context.Context, request *imv1.ListConversationsRequest) (*imv1.ListConversationsResponse, error) {
	page, err := s.service.ListConversations(ctx, request.GetActorUserId(), request.GetCursor(), int(request.GetLimit()))
	if err != nil {
		return nil, imStatus(err)
	}
	items := make([]*imv1.Conversation, 0, len(page.Items))
	for _, value := range page.Items {
		items = append(items, toProtoConversation(value))
	}
	return &imv1.ListConversationsResponse{Items: items, NextCursor: page.NextCursor}, nil
}

func (s *IMServer) ListMessages(ctx context.Context, request *imv1.ListMessagesRequest) (*imv1.ListMessagesResponse, error) {
	page, err := s.service.ListMessages(ctx, request.GetActorUserId(), request.GetConversationId(), request.GetBeforeSeq(), request.GetAfterSeq(), int(request.GetLimit()))
	if err != nil {
		return nil, imStatus(err)
	}
	items := make([]*imv1.Message, 0, len(page.Items))
	for _, value := range page.Items {
		items = append(items, toProtoMessage(value))
	}
	return &imv1.ListMessagesResponse{Items: items, NextCursor: page.NextCursor}, nil
}

func (s *IMServer) SendMessage(ctx context.Context, request *imv1.SendMessageRequest) (*imv1.SendMessageResponse, error) {
	input, err := fromProtoSendMessage(request.GetConversationId(), request.GetActorUserId(), request.GetRecipientUserId(), request.GetClientMessageId(), request.GetType(), request.GetCategory(), request.GetBody(), request.GetContentJson(), request.GetMentionsJson(), request.GetReplyToMessageId())
	if err != nil {
		return nil, imStatus(err)
	}
	value, err := s.service.SendMessage(ctx, input)
	if err != nil {
		return nil, imStatus(err)
	}
	return &imv1.SendMessageResponse{Message: toProtoMessage(value)}, nil
}

func (s *IMServer) SendSystemNotice(ctx context.Context, request *imv1.SendSystemNoticeRequest) (*imv1.SendSystemNoticeResponse, error) {
	typeValue := request.GetType()
	if typeValue == "" {
		typeValue = string(im.MessageSystemNotice)
	}
	input, err := fromProtoSendMessage("", request.GetActorUserId(), request.GetRecipientUserId(), request.GetClientMessageId(), typeValue, string(im.MessageCategoryNotification), request.GetBody(), request.GetContentJson(), request.GetMentionsJson(), request.GetReplyToMessageId())
	if err != nil {
		return nil, imStatus(err)
	}
	value, err := s.service.SendMessage(ctx, input)
	if err != nil {
		return nil, imStatus(err)
	}
	return &imv1.SendSystemNoticeResponse{Message: toProtoMessage(value)}, nil
}

func (s *IMServer) MarkRead(ctx context.Context, request *imv1.MarkReadRequest) (*imv1.MarkReadResponse, error) {
	value, err := s.service.MarkRead(ctx, request.GetActorUserId(), request.GetConversationId(), request.GetSequence())
	if err != nil {
		return nil, imStatus(err)
	}
	return &imv1.MarkReadResponse{Cursor: toProtoReadCursor(value)}, nil
}

func (s *IMServer) RetractMessage(ctx context.Context, request *imv1.RetractMessageRequest) (*imv1.RetractMessageResponse, error) {
	value, err := s.service.RetractMessage(ctx, request.GetActorUserId(), request.GetConversationId(), request.GetMessageId())
	if err != nil {
		return nil, imStatus(err)
	}
	return &imv1.RetractMessageResponse{Message: toProtoMessage(value)}, nil
}

func toProtoConversation(value im.Conversation) *imv1.Conversation {
	result := &imv1.Conversation{
		ConversationId:     value.ConversationID,
		ParticipantA:       value.ParticipantA,
		ParticipantB:       value.ParticipantB,
		LastMessageSeq:     value.LastMessageSeq,
		CreatedAt:          timestamppb.New(value.CreatedAt),
		UpdatedAt:          timestamppb.New(value.UpdatedAt),
		Kind:               string(value.Kind),
		GroupId:            value.GroupID,
		GroupName:          value.GroupName,
		MemberCount:        int32(value.MemberCount),
		ParticipantIds:     append([]string(nil), value.ParticipantIDs...),
		UnreadCount:        int32(value.UnreadCount),
		LastMessagePreview: value.LastMessagePreview,
		LastMessageType:    string(value.LastMessageType),
		LastMessageDeleted: value.LastMessageDeleted,
	}
	if !value.LastMessageAt.IsZero() {
		result.LastMessageAt = timestamppb.New(value.LastMessageAt)
	}
	return result
}

func toProtoMessage(value im.Message) *imv1.Message {
	content, _ := json.Marshal(value.Content)
	mentions, _ := json.Marshal(value.Mentions)
	result := &imv1.Message{
		MessageId:        value.MessageID,
		ConversationId:   value.ConversationID,
		ServerSeq:        value.ServerSeq,
		SenderUserId:     value.SenderUserID,
		RecipientUserId:  value.RecipientUserID,
		ClientMessageId:  value.ClientMessageID,
		Type:             string(value.Type),
		Body:             value.Body,
		CreatedAt:        timestamppb.New(value.CreatedAt),
		Deleted:          value.Deleted,
		Category:         string(value.Category),
		ContentJson:      string(content),
		MentionsJson:     string(mentions),
		ReplyToMessageId: value.ReplyToMessageID,
		Read:             value.Read,
		Status:           string(value.Status),
		RetractedBy:      value.RetractedBy,
		GroupId:          value.GroupID,
		AudienceUserIds:  append([]string(nil), value.AudienceUserIDs...),
	}
	if value.UpdatedAt.IsZero() == false {
		result.UpdatedAt = timestamppb.New(value.UpdatedAt)
	}
	if value.RetractedAt != nil {
		result.RetractedAt = timestamppb.New(*value.RetractedAt)
	}
	return result
}

func toProtoReadCursor(value im.ReadCursor) *imv1.ReadCursor {
	return &imv1.ReadCursor{ConversationId: value.ConversationID, UserId: value.UserID, LastReadSeq: value.LastReadSeq, UpdatedAt: timestamppb.New(value.UpdatedAt)}
}

func imStatus(err error) error {
	switch {
	case errors.Is(err, im.ErrConversationNotFound), errors.Is(err, im.ErrMessageNotFound), errors.Is(err, user.ErrUserNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, im.ErrInvalidConversation), errors.Is(err, im.ErrInvalidMessage), errors.Is(err, im.ErrMessageTooLarge):
		return status.Error(codes.InvalidArgument, err.Error())
	case im.IsPermissionError(err), errors.Is(err, user.ErrUserDisabled):
		return status.Error(codes.PermissionDenied, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

func fromProtoSendMessage(conversationID, senderID, recipientID, clientMessageID, typeValue, category, body, contentJSON, mentionsJSON, replyToMessageID string) (im.SendMessageInput, error) {
	input := im.SendMessageInput{ConversationID: conversationID, SenderUserID: senderID, RecipientUserID: recipientID, ClientMessageID: clientMessageID, Type: im.MessageType(typeValue), Category: im.MessageCategory(category), Body: body, ReplyToMessageID: replyToMessageID}
	if contentJSON != "" && json.Unmarshal([]byte(contentJSON), &input.Content) != nil {
		return im.SendMessageInput{}, im.ErrInvalidMessage
	}
	if mentionsJSON != "" && json.Unmarshal([]byte(mentionsJSON), &input.Mentions) != nil {
		return im.SendMessageInput{}, im.ErrInvalidMessage
	}
	return input, nil
}
