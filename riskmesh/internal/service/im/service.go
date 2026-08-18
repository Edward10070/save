package im

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/riskmesh/riskmesh/internal/service/user"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"github.com/riskmesh/riskmesh/pkg/events"
)

type Service struct {
	repository Repository
	groupStore GroupRepository
	users      UserDirectory
	publisher  bus.Publisher
	logger     *slog.Logger
}

func NewService(repository Repository, users UserDirectory, publisher bus.Publisher, logger *slog.Logger) *Service {
	if publisher == nil {
		publisher = bus.NoopPublisher{}
	}
	if logger == nil {
		logger = slog.Default()
	}
	groupStore, _ := repository.(GroupRepository)
	return &Service{repository: repository, groupStore: groupStore, users: users, publisher: publisher, logger: logger}
}

func (s *Service) GetOrCreateConversation(ctx context.Context, actorID, recipientID string) (Conversation, error) {
	actorID = strings.TrimSpace(actorID)
	recipientID = strings.TrimSpace(recipientID)
	if actorID == "" || recipientID == "" || actorID == recipientID {
		return Conversation{}, ErrInvalidConversation
	}
	if _, err := s.requireUser(ctx, actorID); err != nil {
		return Conversation{}, err
	}
	if allowed, err := s.users.CheckPermission(ctx, actorID, user.PermissionIMSingleRead); err != nil || !allowed {
		if err != nil {
			return Conversation{}, err
		}
		return Conversation{}, user.ErrPermissionDenied
	}
	if allowed, err := s.users.CanMessage(ctx, actorID, recipientID); err != nil || !allowed {
		if err != nil {
			return Conversation{}, err
		}
		return Conversation{}, user.ErrPermissionDenied
	}
	return s.getOrCreate(ctx, actorID, recipientID)
}

func (s *Service) GetConversation(ctx context.Context, conversationID string) (Conversation, error) {
	conversation, err := s.repository.GetConversation(ctx, conversationID)
	if err == nil || s.groupStore == nil || !strings.HasPrefix(conversationID, "gcnv_") {
		return conversation, err
	}
	group, groupErr := s.groupStore.GetGroup(ctx, strings.TrimPrefix(conversationID, "gcnv_"))
	if groupErr != nil {
		return Conversation{}, err
	}
	members, groupErr := s.groupStore.ListGroupMembers(ctx, group.GroupID)
	if groupErr != nil {
		return Conversation{}, groupErr
	}
	return s.groupConversationSummary(ctx, group, members), nil
}

func (s *Service) SendMessage(ctx context.Context, input SendMessageInput) (Message, error) {
	input = NormalizeSendMessageInput(input)
	if input.SenderUserID == "" {
		return Message{}, ErrInvalidMessage
	}
	var conversation Conversation
	var err error
	if input.ConversationID != "" {
		conversation, err = s.GetConversation(ctx, input.ConversationID)
		if err != nil {
			return Message{}, err
		}
	} else if input.GroupID != "" {
		conversation, err = s.getOrCreateGroupConversation(ctx, input.GroupID)
		if err != nil {
			return Message{}, err
		}
		input.ConversationID = conversation.ConversationID
	}
	isGroup := conversation.Kind == ConversationGroup
	if isGroup {
		if !s.isGroupMember(ctx, conversation.GroupID, input.SenderUserID) {
			return Message{}, ErrGroupAccess
		}
		if err := s.requirePermission(ctx, input.SenderUserID, user.PermissionIMGroupSend); err != nil {
			return Message{}, err
		}
		input.GroupID = conversation.GroupID
		input.RecipientUserID = ""
	}
	if input.RecipientUserID == "" && input.ConversationID != "" {
		if isGroup { // group messages have no single recipient
			input.RecipientUserID = ""
		} else if !conversation.HasParticipant(input.SenderUserID) {
			return Message{}, ErrConversationAccess
		} else if conversation.ParticipantA == input.SenderUserID {
			input.RecipientUserID = conversation.ParticipantB
		} else if conversation.ParticipantB == input.SenderUserID {
			input.RecipientUserID = conversation.ParticipantA
		}
	}
	if input.RecipientUserID == "" && !isGroup {
		return Message{}, ErrInvalidMessage
	}
	if input.Type.IsNotification() {
		actor, err := s.requireUser(ctx, input.SenderUserID)
		if err != nil {
			return Message{}, err
		}
		if actor.AccountType != user.AccountSystem {
			return Message{}, user.ErrPermissionDenied
		}
		allowed, err := s.users.CheckPermission(ctx, input.SenderUserID, user.PermissionSystemNoticeSend)
		if err != nil {
			return Message{}, err
		}
		if !allowed {
			return Message{}, user.ErrPermissionDenied
		}
		if input.RecipientUserID != "" {
			if _, err := s.requireUser(ctx, input.RecipientUserID); err != nil {
				return Message{}, err
			}
		}
	} else if !isGroup {
		allowed, err := s.users.CanMessage(ctx, input.SenderUserID, input.RecipientUserID)
		if err != nil {
			return Message{}, err
		}
		if !allowed {
			return Message{}, user.ErrPermissionDenied
		}
	}
	if conversation.ConversationID == "" {
		if input.RecipientUserID == "" {
			return Message{}, ErrInvalidConversation
		}
		conversation, err = s.getOrCreate(ctx, input.SenderUserID, input.RecipientUserID)
		if err != nil {
			return Message{}, err
		}
	}
	if isGroup {
		if !s.isGroupMember(ctx, conversation.GroupID, input.SenderUserID) {
			return Message{}, ErrGroupAccess
		}
		conversation, err = s.repository.GetOrCreateConversation(ctx, conversation)
		if err != nil {
			return Message{}, err
		}
	} else if !conversation.HasParticipant(input.SenderUserID) || !conversation.HasParticipant(input.RecipientUserID) {
		return Message{}, ErrConversationAccess
	}
	if input.Type == MessageQuote {
		if input.Content.Quote == nil || strings.TrimSpace(input.Content.Quote.MessageID) == "" {
			return Message{}, ErrInvalidMessage
		}
		quoteID := strings.TrimSpace(input.Content.Quote.MessageID)
		if input.ReplyToMessageID != "" && strings.TrimSpace(input.ReplyToMessageID) != quoteID {
			return Message{}, ErrInvalidMessage
		}
		referenced, err := s.repository.GetMessage(ctx, conversation.ConversationID, quoteID)
		if err != nil {
			return Message{}, err
		}
		input.ReplyToMessageID = referenced.MessageID
		input.Content.Quote.MessageID = referenced.MessageID
		if input.Content.Quote.SenderUserID == "" {
			input.Content.Quote.SenderUserID = referenced.SenderUserID
		}
		if input.Content.Quote.Preview == "" {
			input.Content.Quote.Preview = messagePreview(referenced)
		}
	}
	now := time.Now().UTC()
	value := Message{MessageID: "msg_" + uuid.NewString(), ConversationID: conversation.ConversationID, GroupID: conversation.GroupID, SenderUserID: input.SenderUserID, RecipientUserID: input.RecipientUserID, ClientMessageID: input.ClientMessageID, Type: input.Type, Category: input.Category, Body: input.Body, Content: input.Content, Mentions: append([]MessageMention(nil), input.Mentions...), ReplyToMessageID: input.ReplyToMessageID, CreatedAt: now}
	value.NormalizeForStorage()
	if err := value.Validate(); err != nil {
		return Message{}, err
	}
	value, err = s.repository.AppendMessage(ctx, value)
	if err != nil {
		return Message{}, err
	}
	if value.GroupID != "" && s.groupStore != nil {
		if group, groupErr := s.groupStore.GetGroup(ctx, value.GroupID); groupErr == nil {
			group.LastMessagePreview = messagePreview(value)
			group.LastMessageAt = value.CreatedAt
			group.UpdatedAt = value.CreatedAt
			if updateErr := s.groupStore.UpdateGroup(ctx, group); updateErr != nil {
				s.logger.WarnContext(ctx, "group_summary_update_failed", "group_id", value.GroupID, "error", updateErr)
			}
		}
	}
	if err := s.publish(ctx, value); err != nil {
		s.logger.WarnContext(ctx, "im_event_publish_failed", "message_id", value.MessageID, "error", err)
	}
	return value, nil
}

func (s *Service) ListConversations(ctx context.Context, actorID, nextCursor string, limit int) (ConversationPage, error) {
	if _, err := s.requireUser(ctx, actorID); err != nil {
		return ConversationPage{}, err
	}
	if err := s.requirePermission(ctx, actorID, user.PermissionIMSingleRead); err != nil {
		return ConversationPage{}, err
	}
	page, err := s.repository.ListConversations(ctx, actorID, nextCursor, limit)
	if err != nil {
		return ConversationPage{}, err
	}
	if s.groupStore == nil {
		return s.withUnreadCounts(ctx, actorID, page)
	}
	groups, err := s.groupStore.ListGroups(ctx, actorID, nextCursor, limit)
	if err != nil {
		return ConversationPage{}, err
	}
	for _, group := range groups.Items {
		members, memberErr := s.groupStore.ListGroupMembers(ctx, group.GroupID)
		if memberErr != nil {
			return ConversationPage{}, memberErr
		}
		conversation := s.groupConversationSummary(ctx, group, members)
		page.Items = append(page.Items, conversation)
	}
	sort.Slice(page.Items, func(i, j int) bool {
		if page.Items[i].UpdatedAt.Equal(page.Items[j].UpdatedAt) {
			return page.Items[i].ConversationID > page.Items[j].ConversationID
		}
		return page.Items[i].UpdatedAt.After(page.Items[j].UpdatedAt)
	})
	limit = normalizeIMLimit(limit)
	if len(page.Items) > limit {
		page.NextCursor = encodeCursor(cursor{Time: page.Items[limit-1].UpdatedAt, ID: page.Items[limit-1].ConversationID})
		page.Items = page.Items[:limit]
	}
	return s.withUnreadCounts(ctx, actorID, page)
}

// ListConversationUpdates is the pull-based invalidation feed used by group
// clients. It returns only conversation metadata and the latest per-
// conversation sequence. Clients fetch message bodies with afterSeq, so a
// group message is written once and never copied to N WebSocket queues.
func (s *Service) ListConversationUpdates(ctx context.Context, actorID, nextCursor string, limit int) (ConversationUpdatePage, error) {
	if _, err := s.requireUser(ctx, actorID); err != nil {
		return ConversationUpdatePage{}, err
	}
	if err := s.requirePermission(ctx, actorID, user.PermissionIMSingleRead); err != nil {
		return ConversationUpdatePage{}, err
	}
	if nextCursor == "" {
		return ConversationUpdatePage{Items: []Conversation{}, NextCursor: encodeCursor(cursor{Time: time.Now().UTC(), ID: "\x00"})}, nil
	}
	limit = normalizeIMLimit(limit)
	direct, err := s.repository.ListConversationUpdates(ctx, actorID, nextCursor, limit+1)
	if err != nil {
		return ConversationUpdatePage{}, err
	}
	items := append([]Conversation(nil), direct.Items...)
	hasMore := direct.NextCursor != ""
	if s.groupStore != nil {
		groups, groupErr := s.groupStore.ListGroupUpdates(ctx, actorID, nextCursor, limit+1)
		if groupErr != nil {
			return ConversationUpdatePage{}, groupErr
		}
		hasMore = hasMore || groups.NextCursor != ""
		for _, group := range groups.Items {
			members, memberErr := s.groupStore.ListGroupMembers(ctx, group.GroupID)
			if memberErr != nil {
				return ConversationUpdatePage{}, memberErr
			}
			items = append(items, s.groupConversationSummary(ctx, group, members))
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].UpdatedAt.Equal(items[j].UpdatedAt) {
			return items[i].ConversationID < items[j].ConversationID
		}
		return items[i].UpdatedAt.Before(items[j].UpdatedAt)
	})
	if len(items) > limit {
		hasMore = true
		items = items[:limit]
	}
	page := ConversationUpdatePage{Items: items, HasMore: hasMore, NextCursor: nextCursor}
	if len(items) > 0 {
		last := items[len(items)-1]
		page.NextCursor = encodeCursor(cursor{Time: last.UpdatedAt, ID: last.ConversationID})
	}
	withCounts, err := s.withUnreadCounts(ctx, actorID, ConversationPage{Items: page.Items})
	if err != nil {
		return ConversationUpdatePage{}, err
	}
	page.Items = withCounts.Items
	return page, nil
}

func (s *Service) groupConversationSummary(ctx context.Context, group Group, members []GroupMember) Conversation {
	value := NewGroupConversation(group, members, group.CreatedAt)
	stored, err := s.repository.GetConversation(ctx, value.ConversationID)
	if err != nil {
		return value
	}
	value.ConversationID = stored.ConversationID
	value.ParticipantKey = stored.ParticipantKey
	value.LastMessageSeq = stored.LastMessageSeq
	value.LastMessageAt = stored.LastMessageAt
	value.LastMessagePreview = stored.LastMessagePreview
	value.LastMessageType = stored.LastMessageType
	value.LastMessageDeleted = stored.LastMessageDeleted
	value.CreatedAt = stored.CreatedAt
	value.UpdatedAt = stored.UpdatedAt
	if group.UpdatedAt.After(value.UpdatedAt) {
		value.UpdatedAt = group.UpdatedAt
	}
	return value
}

func (s *Service) withUnreadCounts(ctx context.Context, actorID string, page ConversationPage) (ConversationPage, error) {
	for index := range page.Items {
		cursor, err := s.repository.GetReadCursor(ctx, page.Items[index].ConversationID, actorID)
		if err != nil {
			return ConversationPage{}, err
		}
		unread, err := s.repository.CountUnreadMessages(ctx, page.Items[index].ConversationID, actorID, cursor.LastReadSeq)
		if err != nil {
			return ConversationPage{}, err
		}
		page.Items[index].UnreadCount = unread
	}
	return page, nil
}

func (s *Service) CreateGroup(ctx context.Context, actorID string, input CreateGroupInput) (GroupDetail, error) {
	if s.groupStore == nil {
		return GroupDetail{}, ErrInvalidGroup
	}
	if _, err := s.requireUser(ctx, actorID); err != nil {
		return GroupDetail{}, err
	}
	if err := s.requirePermission(ctx, actorID, user.PermissionIMGroupSend); err != nil {
		return GroupDetail{}, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || len([]rune(name)) > 80 {
		return GroupDetail{}, ErrInvalidGroup
	}
	now := time.Now().UTC()
	ids := uniqueIDs(append([]string{actorID}, input.MemberIDs...))
	members := make([]GroupMember, 0, len(ids))
	for _, memberID := range ids {
		member, err := s.requireUser(ctx, memberID)
		if err != nil {
			return GroupDetail{}, err
		}
		if member.Status == user.StatusDisabled {
			return GroupDetail{}, user.ErrUserDisabled
		}
		role := "MEMBER"
		if memberID == actorID {
			role = "OWNER"
		}
		members = append(members, GroupMember{GroupID: "", UserID: memberID, Role: role, JoinedAt: now, UpdatedAt: now})
	}
	group := Group{GroupID: "grp_" + uuid.NewString(), Name: name, Description: strings.TrimSpace(input.Description), OwnerUserID: actorID, MemberCount: len(members), CreatedAt: now, UpdatedAt: now}
	for index := range members {
		members[index].GroupID = group.GroupID
	}
	if err := group.Validate(); err != nil {
		return GroupDetail{}, err
	}
	if err := s.groupStore.CreateGroup(ctx, group, members); err != nil {
		return GroupDetail{}, err
	}
	if _, err := s.repository.GetOrCreateConversation(ctx, NewGroupConversation(group, members, now)); err != nil {
		return GroupDetail{}, err
	}
	return GroupDetail{Group: group, Members: members}, nil
}

func (s *Service) GetGroup(ctx context.Context, actorID, groupID string) (GroupDetail, error) {
	if s.groupStore == nil {
		return GroupDetail{}, ErrGroupNotFound
	}
	if err := s.requireGroupMember(ctx, actorID, groupID); err != nil {
		return GroupDetail{}, err
	}
	group, err := s.groupStore.GetGroup(ctx, groupID)
	if err != nil {
		return GroupDetail{}, err
	}
	members, err := s.groupStore.ListGroupMembers(ctx, groupID)
	if err != nil {
		return GroupDetail{}, err
	}
	return GroupDetail{Group: group, Members: members}, nil
}

func (s *Service) ListGroups(ctx context.Context, actorID, cursorValue string, limit int) (GroupPage, error) {
	if s.groupStore == nil {
		return GroupPage{Items: []Group{}}, nil
	}
	if _, err := s.requireUser(ctx, actorID); err != nil {
		return GroupPage{}, err
	}
	if err := s.requirePermission(ctx, actorID, user.PermissionIMGroupRead); err != nil {
		return GroupPage{}, err
	}
	return s.groupStore.ListGroups(ctx, actorID, cursorValue, limit)
}

func (s *Service) UpdateGroup(ctx context.Context, actorID string, input UpdateGroupInput) (Group, error) {
	if err := s.requireGroupMember(ctx, actorID, input.GroupID); err != nil {
		return Group{}, err
	}
	group, err := s.groupStore.GetGroup(ctx, input.GroupID)
	if err != nil {
		return Group{}, err
	}
	if group.OwnerUserID != actorID {
		if permissionErr := s.requirePermission(ctx, actorID, user.PermissionIMGroupManage); permissionErr != nil {
			return Group{}, ErrGroupOwnerRequired
		}
	}
	if input.Name != nil {
		group.Name = strings.TrimSpace(*input.Name)
	}
	if input.Description != nil {
		group.Description = strings.TrimSpace(*input.Description)
	}
	if input.Announcement != nil {
		group.Announcement = strings.TrimSpace(*input.Announcement)
	}
	if input.AvatarURL != nil {
		group.AvatarURL = strings.TrimSpace(*input.AvatarURL)
	}
	group.UpdatedAt = time.Now().UTC()
	if err := group.Validate(); err != nil {
		return Group{}, err
	}
	if err := s.groupStore.UpdateGroup(ctx, group); err != nil {
		return Group{}, err
	}
	return group, nil
}

func (s *Service) AddGroupMembers(ctx context.Context, actorID, groupID string, userIDs []string) (GroupDetail, error) {
	if err := s.requireGroupAdmin(ctx, actorID, groupID); err != nil {
		return GroupDetail{}, err
	}
	group, err := s.groupStore.GetGroup(ctx, groupID)
	if err != nil {
		return GroupDetail{}, err
	}
	now := time.Now().UTC()
	members := make([]GroupMember, 0, len(userIDs))
	for _, memberID := range uniqueIDs(userIDs) {
		if _, err := s.requireUser(ctx, memberID); err != nil {
			return GroupDetail{}, err
		}
		members = append(members, GroupMember{GroupID: groupID, UserID: memberID, Role: "MEMBER", JoinedAt: now, UpdatedAt: now})
	}
	if err := s.groupStore.AddGroupMembers(ctx, groupID, members); err != nil {
		return GroupDetail{}, err
	}
	return s.GetGroup(ctx, actorID, group.GroupID)
}

func (s *Service) RemoveGroupMember(ctx context.Context, actorID, groupID, memberID string) (GroupDetail, error) {
	if actorID != memberID {
		if err := s.requireGroupAdmin(ctx, actorID, groupID); err != nil {
			return GroupDetail{}, err
		}
	} else if err := s.requireGroupMember(ctx, actorID, groupID); err != nil {
		return GroupDetail{}, err
	}
	if err := s.groupStore.RemoveGroupMember(ctx, groupID, memberID); err != nil {
		return GroupDetail{}, err
	}
	return s.GetGroup(ctx, actorID, groupID)
}

func (s *Service) GetGroupConversation(ctx context.Context, actorID, groupID string) (Conversation, error) {
	if err := s.requireGroupMember(ctx, actorID, groupID); err != nil {
		return Conversation{}, err
	}
	return s.getOrCreateGroupConversation(ctx, groupID)
}

func (s *Service) ListConversationMembers(ctx context.Context, conversationID string) ([]string, error) {
	conversation, err := s.GetConversation(ctx, conversationID)
	if err != nil {
		return nil, err
	}
	if conversation.Kind != ConversationGroup {
		return []string{conversation.ParticipantA, conversation.ParticipantB}, nil
	}
	members, err := s.groupStore.ListGroupMembers(ctx, conversation.GroupID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(members))
	for _, member := range members {
		ids = append(ids, member.UserID)
	}
	return ids, nil
}

func (s *Service) ListMessages(ctx context.Context, actorID, conversationID string, beforeSeq, afterSeq int64, limit int) (MessagePage, error) {
	if _, err := s.requireUser(ctx, actorID); err != nil {
		return MessagePage{}, err
	}
	if err := s.requirePermission(ctx, actorID, user.PermissionIMSingleRead); err != nil {
		return MessagePage{}, err
	}
	conversation, err := s.GetConversation(ctx, conversationID)
	if err != nil {
		return MessagePage{}, err
	}
	if err := s.requireConversationMember(ctx, conversation, actorID); err != nil {
		return MessagePage{}, ErrConversationAccess
	}
	page, err := s.repository.ListMessages(ctx, conversationID, beforeSeq, afterSeq, limit)
	if err != nil {
		return MessagePage{}, err
	}
	readCursor, err := s.repository.GetReadCursor(ctx, conversationID, actorID)
	if err != nil {
		return MessagePage{}, err
	}
	var peerReadCursor ReadCursor
	if conversation.Kind != ConversationGroup {
		peerID := conversation.ParticipantA
		if peerID == actorID {
			peerID = conversation.ParticipantB
		}
		peerReadCursor, err = s.repository.GetReadCursor(ctx, conversationID, peerID)
		if err != nil {
			return MessagePage{}, err
		}
	} else {
		// A group message has no single recipient. For the sender's view,
		// consider it read once any other group member has advanced their
		// cursor past the message. The individual read cursors remain the
		// source of truth and are still broadcast to every group member.
		peerReadCursor.LastReadSeq, err = s.groupPeerReadSequence(ctx, conversation, actorID)
		if err != nil {
			return MessagePage{}, err
		}
	}
	for index := range page.Items {
		if page.Items[index].SenderUserID == actorID {
			page.Items[index].Read = page.Items[index].ServerSeq <= peerReadCursor.LastReadSeq
		} else {
			page.Items[index].Read = page.Items[index].ServerSeq <= readCursor.LastReadSeq
		}
		page.Items[index].Status = page.Items[index].EffectiveStatus()
	}
	return page, nil
}

func (s *Service) groupPeerReadSequence(ctx context.Context, conversation Conversation, actorID string) (int64, error) {
	if conversation.GroupID == "" {
		return 0, nil
	}
	// The repository uses an indexed max query. Reading one group message no
	// longer scans every member's cursor, which is important for large groups.
	return s.repository.MaxReadSequence(ctx, conversation.ConversationID, actorID)
}

func (s *Service) MarkRead(ctx context.Context, actorID, conversationID string, sequence int64) (ReadCursor, error) {
	if sequence < 0 {
		return ReadCursor{}, ErrInvalidMessage
	}
	if _, err := s.requireUser(ctx, actorID); err != nil {
		return ReadCursor{}, err
	}
	if err := s.requirePermission(ctx, actorID, user.PermissionIMSingleRead); err != nil {
		return ReadCursor{}, err
	}
	conversation, err := s.GetConversation(ctx, conversationID)
	if err != nil {
		return ReadCursor{}, err
	}
	if err := s.requireConversationMember(ctx, conversation, actorID); err != nil {
		return ReadCursor{}, ErrConversationAccess
	}
	if sequence > conversation.LastMessageSeq {
		sequence = conversation.LastMessageSeq
	}
	return s.repository.MarkRead(ctx, ReadCursor{ConversationID: conversationID, UserID: actorID, LastReadSeq: sequence})
}

func (s *Service) GetReadCursor(ctx context.Context, actorID, conversationID string) (ReadCursor, error) {
	if _, err := s.requireUser(ctx, actorID); err != nil {
		return ReadCursor{}, err
	}
	conversation, err := s.GetConversation(ctx, conversationID)
	if err != nil {
		return ReadCursor{}, err
	}
	if err := s.requireConversationMember(ctx, conversation, actorID); err != nil {
		return ReadCursor{}, ErrConversationAccess
	}
	return s.repository.GetReadCursor(ctx, conversationID, actorID)
}

func (s *Service) GetPeerReadCursor(ctx context.Context, actorID, conversationID string) (ReadCursor, error) {
	if _, err := s.requireUser(ctx, actorID); err != nil {
		return ReadCursor{}, err
	}
	if err := s.requirePermission(ctx, actorID, user.PermissionIMSingleRead); err != nil {
		return ReadCursor{}, err
	}
	conversation, err := s.GetConversation(ctx, conversationID)
	if err != nil {
		return ReadCursor{}, err
	}
	if err := s.requireConversationMember(ctx, conversation, actorID); err != nil {
		return ReadCursor{}, ErrConversationAccess
	}
	if conversation.Kind == ConversationGroup {
		sequence, sequenceErr := s.repository.MaxReadSequence(ctx, conversationID, actorID)
		if sequenceErr != nil {
			return ReadCursor{}, sequenceErr
		}
		return ReadCursor{ConversationID: conversationID, LastReadSeq: sequence}, nil
	}
	peerID := conversation.ParticipantA
	if peerID == actorID {
		peerID = conversation.ParticipantB
	}
	return s.repository.GetReadCursor(ctx, conversationID, peerID)
}

func (s *Service) RetractMessage(ctx context.Context, actorID, conversationID, messageID string) (Message, error) {
	actorID = strings.TrimSpace(actorID)
	conversationID = strings.TrimSpace(conversationID)
	messageID = strings.TrimSpace(messageID)
	if actorID == "" || conversationID == "" || messageID == "" {
		return Message{}, ErrInvalidMessage
	}
	if _, err := s.requireUser(ctx, actorID); err != nil {
		return Message{}, err
	}
	conversation, err := s.GetConversation(ctx, conversationID)
	if err != nil {
		return Message{}, err
	}
	message, err := s.repository.GetMessage(ctx, conversationID, messageID)
	if err != nil {
		return Message{}, err
	}
	if message.SenderUserID != actorID {
		allowed, permissionErr := s.users.CheckPermission(ctx, actorID, user.PermissionIMSingleModerate)
		if permissionErr != nil {
			return Message{}, permissionErr
		}
		if !allowed {
			return Message{}, user.ErrPermissionDenied
		}
	} else if err := s.requireConversationMember(ctx, conversation, actorID); err != nil {
		return Message{}, ErrConversationAccess
	}
	if message.Status == MessageStatusRetracted || message.Deleted {
		message.Status = MessageStatusRetracted
		return message, nil
	}
	if err := s.requireConversationMember(ctx, conversation, actorID); err != nil {
		allowed, permissionErr := s.users.CheckPermission(ctx, actorID, user.PermissionIMSingleModerate)
		if permissionErr != nil || !allowed {
			if permissionErr != nil {
				return Message{}, permissionErr
			}
			return Message{}, user.ErrPermissionDenied
		}
	}
	value, err := s.repository.RetractMessage(ctx, conversationID, messageID, actorID, time.Now().UTC())
	if err != nil {
		return Message{}, err
	}
	if value.GroupID != "" && conversation.LastMessageSeq == value.ServerSeq && s.groupStore != nil {
		if group, groupErr := s.groupStore.GetGroup(ctx, value.GroupID); groupErr == nil {
			group.LastMessagePreview = messagePreview(value)
			group.LastMessageAt = value.UpdatedAt
			group.UpdatedAt = value.UpdatedAt
			_ = s.groupStore.UpdateGroup(ctx, group)
		}
	}
	return value, nil
}

func (s *Service) Ping(ctx context.Context) error   { return s.repository.Ping(ctx) }
func (s *Service) Health(ctx context.Context) error { return s.Ping(ctx) }
func (s *Service) Name() string                     { return "im-service" }
func (s *Service) Start(context.Context) error      { return nil }
func (s *Service) Stop(ctx context.Context) error   { return s.Close(ctx) }
func (s *Service) Close(ctx context.Context) error {
	if err := s.publisher.Close(); err != nil {
		return err
	}
	return s.repository.Close(ctx)
}

func (s *Service) getOrCreate(ctx context.Context, participantA, participantB string) (Conversation, error) {
	a, b, key, err := CanonicalParticipants(participantA, participantB)
	if err != nil {
		return Conversation{}, err
	}
	now := time.Now().UTC()
	return s.repository.GetOrCreateConversation(ctx, Conversation{ConversationID: "cnv_" + conversationDigest(a, b), Kind: ConversationDirect, ParticipantKey: key, ParticipantA: a, ParticipantB: b, CreatedAt: now, UpdatedAt: now})
}

func (s *Service) getOrCreateGroupConversation(ctx context.Context, groupID string) (Conversation, error) {
	if s.groupStore == nil {
		return Conversation{}, ErrGroupNotFound
	}
	group, err := s.groupStore.GetGroup(ctx, groupID)
	if err != nil {
		return Conversation{}, err
	}
	members, err := s.groupStore.ListGroupMembers(ctx, groupID)
	if err != nil {
		return Conversation{}, err
	}
	return s.repository.GetOrCreateConversation(ctx, NewGroupConversation(group, members, group.CreatedAt))
}

func (s *Service) isGroupMember(ctx context.Context, groupID, userID string) bool {
	if s.groupStore == nil {
		return false
	}
	members, err := s.groupStore.ListGroupMembers(ctx, groupID)
	if err != nil {
		return false
	}
	for _, member := range members {
		if member.UserID == userID {
			return true
		}
	}
	return false
}

func (s *Service) requireGroupMember(ctx context.Context, userID, groupID string) error {
	if _, err := s.requireUser(ctx, userID); err != nil {
		return err
	}
	if err := s.requirePermission(ctx, userID, user.PermissionIMGroupRead); err != nil {
		return err
	}
	if !s.isGroupMember(ctx, groupID, userID) {
		return ErrGroupAccess
	}
	return nil
}

func (s *Service) requireConversationMember(ctx context.Context, conversation Conversation, userID string) error {
	if conversation.Kind == ConversationGroup {
		return s.requireGroupMember(ctx, userID, conversation.GroupID)
	}
	if !conversation.HasParticipant(userID) {
		return ErrConversationAccess
	}
	return nil
}

func (s *Service) requireGroupAdmin(ctx context.Context, userID, groupID string) error {
	if err := s.requireGroupMember(ctx, userID, groupID); err != nil {
		return err
	}
	group, err := s.groupStore.GetGroup(ctx, groupID)
	if err != nil {
		return err
	}
	if group.OwnerUserID == userID {
		return nil
	}
	allowed, err := s.users.CheckPermission(ctx, userID, user.PermissionIMGroupManage)
	if err != nil || !allowed {
		return ErrGroupOwnerRequired
	}
	return nil
}

func uniqueIDs(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func (s *Service) requireUser(ctx context.Context, userID string) (user.User, error) {
	value, err := s.users.Get(ctx, userID)
	if err != nil {
		return user.User{}, err
	}
	if value.Status == user.StatusDisabled {
		return user.User{}, user.ErrUserDisabled
	}
	return value, nil
}

func (s *Service) requirePermission(ctx context.Context, userID string, permission user.Permission) error {
	allowed, err := s.users.CheckPermission(ctx, userID, permission)
	if err != nil {
		return err
	}
	if !allowed {
		return user.ErrPermissionDenied
	}
	return nil
}

func (s *Service) publish(ctx context.Context, value Message) error {
	event, err := events.New(EventMessageSent, "im-service", value.ConversationID, value)
	if err != nil {
		return err
	}
	event.PartitionKey = value.ConversationID
	return s.publisher.Publish(ctx, EventsTopic, event)
}

func (s *Service) publishRetraction(ctx context.Context, value Message) error {
	event, err := events.New(EventMessageRetracted, "im-service", value.ConversationID, value)
	if err != nil {
		return err
	}
	event.PartitionKey = value.ConversationID
	return s.publisher.Publish(ctx, EventsTopic, event)
}

// HandleCommand is the Kafka consumer entrypoint for commands emitted by the
// WebSocket gateway. Business failures become rejection events so malformed or
// unauthorized user input does not poison the Kafka partition forever.
func (s *Service) HandleCommand(ctx context.Context, event events.Envelope) error {
	switch event.EventType {
	case CommandSendMessage:
		var command SendMessageCommand
		if err := json.Unmarshal(event.Payload, &command); err != nil {
			return nil
		}
		if _, err := s.SendMessage(ctx, command.Input); err != nil {
			return s.publishRejected(ctx, command, err)
		}
		return nil
	case CommandMarkRead:
		var command MarkReadCommand
		if err := json.Unmarshal(event.Payload, &command); err != nil {
			return nil
		}
		cursor, err := s.MarkRead(ctx, command.UserID, command.ConversationID, command.Sequence)
		if err != nil {
			return s.publishReadRejected(ctx, command, err)
		}
		return s.publishReadUpdated(ctx, cursor, command.RequestID)
	case CommandRetract:
		var command RetractMessageCommand
		if err := json.Unmarshal(event.Payload, &command); err != nil {
			return nil
		}
		message, err := s.RetractMessage(ctx, command.UserID, command.ConversationID, command.MessageID)
		if err != nil {
			return s.publishRetractRejected(ctx, command, err)
		}
		return s.publishRetraction(ctx, message)
	default:
		return nil
	}
}

func (s *Service) publishRejected(ctx context.Context, command SendMessageCommand, err error) error {
	rejected := MessageRejected{RequestID: command.RequestID, ConversationID: command.Input.ConversationID, UserID: command.Input.SenderUserID, ClientMessageID: command.Input.ClientMessageID, Code: messageErrorCode(err), Message: err.Error()}
	partitionKey := command.Input.ConversationID
	event, eventErr := events.New(EventMessageRejected, "im-service", partitionKey, rejected)
	if eventErr != nil {
		return eventErr
	}
	event.PartitionKey = partitionKey
	return s.publisher.Publish(ctx, EventsTopic, event)
}

func (s *Service) publishReadUpdated(ctx context.Context, cursor ReadCursor, requestID string) error {
	payload := struct {
		RequestID string     `json:"requestId"`
		Cursor    ReadCursor `json:"cursor"`
	}{RequestID: requestID, Cursor: cursor}
	event, err := events.New(EventReadUpdated, "im-service", cursor.ConversationID, payload)
	if err != nil {
		return err
	}
	event.PartitionKey = cursor.ConversationID
	return s.publisher.Publish(ctx, EventsTopic, event)
}

func (s *Service) publishReadRejected(ctx context.Context, command MarkReadCommand, err error) error {
	payload := MessageRejected{RequestID: command.RequestID, ConversationID: command.ConversationID, UserID: command.UserID, Code: messageErrorCode(err), Message: err.Error()}
	event, eventErr := events.New(EventMessageRejected, "im-service", command.ConversationID, payload)
	if eventErr != nil {
		return eventErr
	}
	event.PartitionKey = command.ConversationID
	return s.publisher.Publish(ctx, EventsTopic, event)
}

func (s *Service) publishRetractRejected(ctx context.Context, command RetractMessageCommand, err error) error {
	payload := MessageRejected{RequestID: command.RequestID, ConversationID: command.ConversationID, UserID: command.UserID, ClientMessageID: command.ClientMessageID, MessageID: command.MessageID, Code: messageErrorCode(err), Message: err.Error()}
	event, eventErr := events.New(EventMessageRejected, "im-service", command.ConversationID, payload)
	if eventErr != nil {
		return eventErr
	}
	event.PartitionKey = command.ConversationID
	return s.publisher.Publish(ctx, EventsTopic, event)
}

func messageErrorCode(err error) string {
	switch {
	case errors.Is(err, user.ErrPermissionDenied), errors.Is(err, user.ErrUserDisabled), errors.Is(err, ErrConversationAccess):
		return MessageErrorPermissionDenied
	case errors.Is(err, ErrConversationNotFound), errors.Is(err, ErrMessageNotFound), errors.Is(err, user.ErrUserNotFound):
		return MessageErrorNotFound
	case errors.Is(err, ErrMessageTooLarge):
		return MessageErrorTooLarge
	default:
		return MessageErrorInvalid
	}
}

func IsPermissionError(err error) bool {
	return errors.Is(err, user.ErrPermissionDenied) || errors.Is(err, user.ErrUserDisabled) || errors.Is(err, ErrConversationAccess)
}
