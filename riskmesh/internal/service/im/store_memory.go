package im

import (
	"context"
	"sort"
	"strconv"
	"sync"
	"time"
)

type MemoryRepository struct {
	mu            sync.RWMutex
	conversations map[string]Conversation
	byParticipant map[string]string
	buckets       map[string]map[int64][]Message
	messageByID   map[string]Message
	idempotency   map[string]Message
	readCursors   map[string]ReadCursor
	groups        map[string]Group
	groupMembers  map[string]map[string]GroupMember
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{conversations: make(map[string]Conversation), byParticipant: make(map[string]string), buckets: make(map[string]map[int64][]Message), messageByID: make(map[string]Message), idempotency: make(map[string]Message), readCursors: make(map[string]ReadCursor), groups: make(map[string]Group), groupMembers: make(map[string]map[string]GroupMember)}
}

func (r *MemoryRepository) GetOrCreateConversation(_ context.Context, value Conversation) (Conversation, error) {
	if value.ConversationID == "" || value.ParticipantKey == "" {
		return Conversation{}, ErrInvalidConversation
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if id, ok := r.byParticipant[value.ParticipantKey]; ok {
		return r.conversations[id], nil
	}
	r.conversations[value.ConversationID] = value
	r.byParticipant[value.ParticipantKey] = value.ConversationID
	return value, nil
}

func (r *MemoryRepository) GetConversation(_ context.Context, conversationID string) (Conversation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.conversations[conversationID]
	if !ok {
		return Conversation{}, ErrConversationNotFound
	}
	return value, nil
}

func (r *MemoryRepository) ListConversations(_ context.Context, userID, next string, limit int) (ConversationPage, error) {
	r.mu.RLock()
	items := make([]Conversation, 0)
	for _, value := range r.conversations {
		if value.Kind == ConversationDirect && value.HasParticipant(userID) {
			items = append(items, value)
		}
	}
	r.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool {
		if items[i].UpdatedAt.Equal(items[j].UpdatedAt) {
			return items[i].ConversationID > items[j].ConversationID
		}
		return items[i].UpdatedAt.After(items[j].UpdatedAt)
	})
	return paginateConversations(items, next, limit)
}

func (r *MemoryRepository) ListConversationUpdates(_ context.Context, userID, next string, limit int) (ConversationPage, error) {
	r.mu.RLock()
	items := make([]Conversation, 0)
	for _, value := range r.conversations {
		if value.Kind == ConversationDirect && value.HasParticipant(userID) {
			items = append(items, value)
		}
	}
	r.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool {
		if items[i].UpdatedAt.Equal(items[j].UpdatedAt) {
			return items[i].ConversationID < items[j].ConversationID
		}
		return items[i].UpdatedAt.Before(items[j].UpdatedAt)
	})
	if next != "" {
		value, err := decodeCursor(next)
		if err != nil {
			return ConversationPage{}, err
		}
		filtered := items[:0]
		for _, item := range items {
			if item.UpdatedAt.After(value.Time) || (item.UpdatedAt.Equal(value.Time) && item.ConversationID > value.ID) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	return paginateUpdateConversations(items, limit), nil
}

func (r *MemoryRepository) CreateGroup(_ context.Context, value Group, members []GroupMember) error {
	if err := value.Validate(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.groups[value.GroupID]; exists {
		return ErrGroupAlreadyExists
	}
	r.groups[value.GroupID] = value
	r.groupMembers[value.GroupID] = make(map[string]GroupMember, len(members))
	for _, member := range members {
		r.groupMembers[value.GroupID][member.UserID] = member
	}
	return nil
}

func (r *MemoryRepository) GetGroup(_ context.Context, groupID string) (Group, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.groups[groupID]
	if !ok {
		return Group{}, ErrGroupNotFound
	}
	return value, nil
}

func (r *MemoryRepository) UpdateGroup(_ context.Context, value Group) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.groups[value.GroupID]; !ok {
		return ErrGroupNotFound
	}
	if err := value.Validate(); err != nil {
		return err
	}
	r.groups[value.GroupID] = value
	return nil
}

func (r *MemoryRepository) ListGroups(_ context.Context, userID, next string, limit int) (GroupPage, error) {
	r.mu.RLock()
	items := make([]Group, 0)
	for groupID, value := range r.groups {
		if r.groupMemberLocked(groupID, userID) {
			items = append(items, value)
		}
	}
	r.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool {
		if items[i].UpdatedAt.Equal(items[j].UpdatedAt) {
			return items[i].GroupID > items[j].GroupID
		}
		return items[i].UpdatedAt.After(items[j].UpdatedAt)
	})
	if next != "" {
		value, err := decodeCursor(next)
		if err != nil {
			return GroupPage{}, err
		}
		filtered := items[:0]
		for _, item := range items {
			if item.UpdatedAt.Before(value.Time) || (item.UpdatedAt.Equal(value.Time) && item.GroupID < value.ID) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	limit = normalizeIMLimit(limit)
	page := GroupPage{}
	if len(items) > limit {
		page.NextCursor = encodeCursor(cursor{Time: items[limit-1].UpdatedAt, ID: items[limit-1].GroupID})
		items = items[:limit]
	}
	page.Items = items
	return page, nil
}

func (r *MemoryRepository) ListGroupUpdates(_ context.Context, userID, next string, limit int) (GroupPage, error) {
	r.mu.RLock()
	items := make([]Group, 0)
	for groupID, value := range r.groups {
		if r.groupMemberLocked(groupID, userID) {
			items = append(items, value)
		}
	}
	r.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool {
		left, right := "gcnv_"+items[i].GroupID, "gcnv_"+items[j].GroupID
		if items[i].UpdatedAt.Equal(items[j].UpdatedAt) {
			return left < right
		}
		return items[i].UpdatedAt.Before(items[j].UpdatedAt)
	})
	if next != "" {
		value, err := decodeCursor(next)
		if err != nil {
			return GroupPage{}, err
		}
		filtered := items[:0]
		for _, item := range items {
			conversationID := "gcnv_" + item.GroupID
			if item.UpdatedAt.After(value.Time) || (item.UpdatedAt.Equal(value.Time) && conversationID > value.ID) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	limit = normalizeIMLimit(limit)
	page := GroupPage{Items: items}
	if len(items) > limit {
		last := items[limit-1]
		page.NextCursor = encodeCursor(cursor{Time: last.UpdatedAt, ID: "gcnv_" + last.GroupID})
		page.Items = items[:limit]
	}
	return page, nil
}

func (r *MemoryRepository) ListGroupMembers(_ context.Context, groupID string) ([]GroupMember, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if _, ok := r.groups[groupID]; !ok {
		return nil, ErrGroupNotFound
	}
	items := make([]GroupMember, 0, len(r.groupMembers[groupID]))
	for _, value := range r.groupMembers[groupID] {
		items = append(items, value)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].JoinedAt.Before(items[j].JoinedAt) })
	return items, nil
}

func (r *MemoryRepository) AddGroupMembers(_ context.Context, groupID string, members []GroupMember) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.groups[groupID]; !ok {
		return ErrGroupNotFound
	}
	if r.groupMembers[groupID] == nil {
		r.groupMembers[groupID] = make(map[string]GroupMember)
	}
	group := r.groups[groupID]
	for _, member := range members {
		if _, exists := r.groupMembers[groupID][member.UserID]; exists {
			continue
		}
		r.groupMembers[groupID][member.UserID] = member
		group.MemberCount++
	}
	group.UpdatedAt = time.Now().UTC()
	r.groups[groupID] = group
	return nil
}

func (r *MemoryRepository) RemoveGroupMember(_ context.Context, groupID, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	group, ok := r.groups[groupID]
	if !ok {
		return ErrGroupNotFound
	}
	member, ok := r.groupMembers[groupID][userID]
	if !ok {
		return ErrGroupNotFound
	}
	if member.Role == "OWNER" {
		return ErrGroupOwnerRequired
	}
	delete(r.groupMembers[groupID], userID)
	delete(r.readCursors, "gcnv_"+groupID+":"+userID)
	group.MemberCount--
	group.UpdatedAt = time.Now().UTC()
	r.groups[groupID] = group
	return nil
}

func (r *MemoryRepository) groupMemberLocked(groupID, userID string) bool {
	_, ok := r.groupMembers[groupID][userID]
	return ok
}

func paginateConversations(items []Conversation, next string, limit int) (ConversationPage, error) {
	if next != "" {
		value, err := decodeCursor(next)
		if err != nil {
			return ConversationPage{}, err
		}
		filtered := items[:0]
		for _, item := range items {
			if item.UpdatedAt.Before(value.Time) || (item.UpdatedAt.Equal(value.Time) && item.ConversationID < value.ID) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	limit = normalizeIMLimit(limit)
	page := ConversationPage{}
	if len(items) > limit {
		page.NextCursor = encodeCursor(cursor{Time: items[limit-1].UpdatedAt, ID: items[limit-1].ConversationID})
		items = items[:limit]
	}
	page.Items = items
	return page, nil
}

func paginateUpdateConversations(items []Conversation, limit int) ConversationPage {
	limit = normalizeIMLimit(limit)
	page := ConversationPage{Items: items}
	if len(items) > limit {
		last := items[limit-1]
		page.NextCursor = encodeCursor(cursor{Time: last.UpdatedAt, ID: last.ConversationID})
		page.Items = items[:limit]
	}
	return page
}

func (r *MemoryRepository) AppendMessage(_ context.Context, value Message) (Message, error) {
	if err := value.Validate(); err != nil {
		return Message{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	conversation, ok := r.conversations[value.ConversationID]
	if !ok {
		return Message{}, ErrConversationNotFound
	}
	if value.ClientMessageID != "" {
		if existing, exists := r.idempotency[messageIdempotencyKey(value.ConversationID, value.ClientMessageID)]; exists {
			return existing, nil
		}
	}
	value.ServerSeq = conversation.LastMessageSeq + 1
	if value.CreatedAt.IsZero() {
		value.CreatedAt = time.Now().UTC()
	}
	value.NormalizeForStorage()
	conversation.LastMessageSeq = value.ServerSeq
	conversation.LastMessageAt = value.CreatedAt
	conversation.LastMessagePreview = messagePreview(value)
	conversation.LastMessageType = value.Type
	conversation.LastMessageDeleted = false
	conversation.UpdatedAt = value.CreatedAt
	r.conversations[value.ConversationID] = conversation
	conversationKey := value.ConversationID
	if r.buckets[conversationKey] == nil {
		r.buckets[conversationKey] = make(map[int64][]Message)
	}
	bucketNo := messagePartitionNumber(value.ServerSeq)
	r.buckets[conversationKey][bucketNo] = append(r.buckets[conversationKey][bucketNo], value)
	r.messageByID[value.MessageID] = value
	if value.ClientMessageID != "" {
		r.idempotency[messageIdempotencyKey(value.ConversationID, value.ClientMessageID)] = value
	}
	return value, nil
}

func (r *MemoryRepository) GetMessage(_ context.Context, conversationID, messageID string) (Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if _, ok := r.conversations[conversationID]; !ok {
		return Message{}, ErrMessageNotFound
	}
	value, ok := r.messageByID[messageID]
	if !ok || value.ConversationID != conversationID {
		return Message{}, ErrMessageNotFound
	}
	if value.Status == "" {
		value.Status = MessageStatusSent
	}
	return value, nil
}

func (r *MemoryRepository) RetractMessage(_ context.Context, conversationID, messageID, actorID string, at time.Time) (Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.conversations[conversationID]; !ok {
		return Message{}, ErrMessageNotFound
	}
	value, ok := r.messageByID[messageID]
	if !ok || value.ConversationID != conversationID {
		return Message{}, ErrMessageNotFound
	}
	if value.Status == MessageStatusRetracted || value.Deleted {
		value.Status = MessageStatusRetracted
		return value, nil
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	value.Status = MessageStatusRetracted
	value.Deleted = true
	value.RetractedBy = actorID
	value.RetractedAt = &at
	value.UpdatedAt = at
	value.Body = ""
	value.Content = MessageContent{}
	value.Mentions = nil
	value.ReplyToMessageID = ""
	key := conversationID
	bucketNo := messagePartitionNumber(value.ServerSeq)
	items := r.buckets[key][bucketNo]
	for index := range items {
		if items[index].MessageID == messageID {
			items[index] = value
			break
		}
	}
	r.buckets[key][bucketNo] = items
	r.messageByID[messageID] = value
	conversation := r.conversations[conversationID]
	if conversation.LastMessageSeq == value.ServerSeq {
		conversation.LastMessagePreview = "消息已撤回"
		conversation.LastMessageType = value.Type
		conversation.LastMessageDeleted = true
		conversation.UpdatedAt = at
		r.conversations[conversationID] = conversation
	}
	return value, nil
}

func (r *MemoryRepository) ListMessages(_ context.Context, conversationID string, beforeSeq, afterSeq int64, limit int) (MessagePage, error) {
	r.mu.RLock()
	_, ok := r.conversations[conversationID]
	if !ok {
		r.mu.RUnlock()
		return MessagePage{}, ErrConversationNotFound
	}
	items := make([]Message, 0)
	for _, bucket := range r.buckets[conversationID] {
		items = append(items, bucket...)
	}
	r.mu.RUnlock()
	filtered := items[:0]
	for _, item := range items {
		if beforeSeq > 0 && item.ServerSeq >= beforeSeq {
			continue
		}
		if afterSeq > 0 && item.ServerSeq <= afterSeq {
			continue
		}
		filtered = append(filtered, item)
	}
	items = filtered
	forward := afterSeq > 0
	sort.Slice(items, func(i, j int) bool {
		if forward {
			return items[i].ServerSeq < items[j].ServerSeq
		}
		return items[i].ServerSeq > items[j].ServerSeq
	})
	limit = normalizeIMLimit(limit)
	page := MessagePage{}
	if len(items) > limit {
		page.NextCursor = strconv.FormatInt(items[limit-1].ServerSeq, 10)
		items = items[:limit]
	}
	if !forward {
		for left, right := 0, len(items)-1; left < right; left, right = left+1, right-1 {
			items[left], items[right] = items[right], items[left]
		}
	}
	page.Items = items
	return page, nil
}

func (r *MemoryRepository) CountUnreadMessages(_ context.Context, conversationID, userID string, afterSeq int64) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	count := 0
	for _, messages := range r.buckets[conversationID] {
		for _, message := range messages {
			if message.ServerSeq > afterSeq && message.SenderUserID != userID && !message.Deleted {
				count++
			}
		}
	}
	return count, nil
}

func (r *MemoryRepository) MarkRead(_ context.Context, value ReadCursor) (ReadCursor, error) {
	if value.ConversationID == "" || value.UserID == "" || value.LastReadSeq < 0 {
		return ReadCursor{}, ErrInvalidConversation
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	key := value.ConversationID + ":" + value.UserID
	old := r.readCursors[key]
	if value.LastReadSeq < old.LastReadSeq {
		value.LastReadSeq = old.LastReadSeq
	}
	value.UpdatedAt = time.Now().UTC()
	r.readCursors[key] = value
	return value, nil
}

func (r *MemoryRepository) GetReadCursor(_ context.Context, conversationID, userID string) (ReadCursor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.readCursors[conversationID+":"+userID]
	if !ok {
		return ReadCursor{ConversationID: conversationID, UserID: userID}, nil
	}
	return value, nil
}

func (r *MemoryRepository) MaxReadSequence(_ context.Context, conversationID, excludeUserID string) (int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var latest int64
	for _, value := range r.readCursors {
		if value.ConversationID == conversationID && value.UserID != excludeUserID && value.LastReadSeq > latest {
			latest = value.LastReadSeq
		}
	}
	return latest, nil
}

func (r *MemoryRepository) Ping(context.Context) error  { return nil }
func (r *MemoryRepository) Close(context.Context) error { return nil }

func normalizeIMLimit(value int) int {
	if value <= 0 {
		return DefaultIMPageLimit
	}
	if value > MaxIMPageLimit {
		return MaxIMPageLimit
	}
	return value
}
