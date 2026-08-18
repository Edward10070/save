package im

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/riskmesh/riskmesh/internal/service/user"
	"github.com/riskmesh/riskmesh/pkg/bus"
)

func TestSingleChatPersistenceAndIdempotency(t *testing.T) {
	directory := newFakeDirectory(
		fakeUser("usr_alice", user.AccountNormal),
		fakeUser("usr_bob", user.AccountNormal),
		fakeUser("usr_system", user.AccountSystem),
	)
	service := NewService(NewMemoryRepository(), directory, bus.NoopPublisher{}, nil)
	conversation, err := service.GetOrCreateConversation(context.Background(), "usr_alice", "usr_bob")
	if err != nil {
		t.Fatalf("get conversation: %v", err)
	}
	reversed, err := service.GetOrCreateConversation(context.Background(), "usr_bob", "usr_alice")
	if err != nil {
		t.Fatalf("get reversed conversation: %v", err)
	}
	if conversation.ConversationID != reversed.ConversationID || conversation.ParticipantA != "usr_alice" || conversation.ParticipantB != "usr_bob" {
		t.Fatalf("conversation was not canonical: %+v %+v", conversation, reversed)
	}

	first, err := service.SendMessage(context.Background(), SendMessageInput{ConversationID: conversation.ConversationID, SenderUserID: "usr_alice", RecipientUserID: "usr_bob", ClientMessageID: "client-1", Body: "hello"})
	if err != nil {
		t.Fatalf("send first: %v", err)
	}
	retry, err := service.SendMessage(context.Background(), SendMessageInput{ConversationID: conversation.ConversationID, SenderUserID: "usr_alice", RecipientUserID: "usr_bob", ClientMessageID: "client-1", Body: "hello"})
	if err != nil {
		t.Fatalf("send retry: %v", err)
	}
	if retry.MessageID != first.MessageID || retry.ServerSeq != 1 {
		t.Fatalf("retry was not idempotent: first=%+v retry=%+v", first, retry)
	}

	second, err := service.SendMessage(context.Background(), SendMessageInput{ConversationID: conversation.ConversationID, SenderUserID: "usr_bob", RecipientUserID: "usr_alice", Body: "hi back"})
	if err != nil {
		t.Fatalf("send second: %v", err)
	}
	if second.ServerSeq != 2 {
		t.Fatalf("second sequence=%d", second.ServerSeq)
	}
	conversationPage, err := service.ListConversations(context.Background(), "usr_alice", "", 10)
	if err != nil || len(conversationPage.Items) != 1 || conversationPage.Items[0].UnreadCount != 1 {
		t.Fatalf("unread conversation summary err=%v page=%+v", err, conversationPage)
	}
	page, err := service.ListMessages(context.Background(), "usr_alice", conversation.ConversationID, 0, 0, 100)
	if err != nil || len(page.Items) != 2 {
		t.Fatalf("history err=%v page=%+v", err, page)
	}
	if _, err := service.MarkRead(context.Background(), "usr_alice", conversation.ConversationID, 99); err != nil {
		t.Fatalf("mark read: %v", err)
	}
	cursor, err := service.GetReadCursor(context.Background(), "usr_alice", conversation.ConversationID)
	if err != nil || cursor.LastReadSeq != 2 {
		t.Fatalf("read cursor err=%v cursor=%+v", err, cursor)
	}
	latest, err := service.ListMessages(context.Background(), "usr_alice", conversation.ConversationID, 0, 0, 1)
	if err != nil || len(latest.Items) != 1 || latest.Items[0].ServerSeq != 2 || latest.NextCursor != "2" {
		t.Fatalf("latest page err=%v page=%+v", err, latest)
	}
	older, err := service.ListMessages(context.Background(), "usr_alice", conversation.ConversationID, 2, 0, 10)
	if err != nil || len(older.Items) != 1 || older.Items[0].ServerSeq != 1 {
		t.Fatalf("older page err=%v page=%+v", err, older)
	}

	normalNotice, err := service.SendMessage(context.Background(), SendMessageInput{SenderUserID: "usr_alice", RecipientUserID: "usr_bob", Type: MessageSystemNotice, Body: "not allowed"})
	if !errors.Is(err, user.ErrPermissionDenied) || normalNotice.MessageID != "" {
		t.Fatalf("normal system notice err=%v value=%+v", err, normalNotice)
	}
	notice, err := service.SendMessage(context.Background(), SendMessageInput{SenderUserID: "usr_system", RecipientUserID: "usr_alice", Type: MessageSystemNotice, Body: "risk event"})
	if err != nil || notice.Type != MessageSystemNotice || notice.ServerSeq != 1 {
		t.Fatalf("system notice err=%v value=%+v", err, notice)
	}
	retracted, err := service.RetractMessage(context.Background(), "usr_alice", conversation.ConversationID, first.MessageID)
	if err != nil || retracted.Status != MessageStatusRetracted || retracted.Body != "" || !retracted.Deleted {
		t.Fatalf("retract err=%v value=%+v", err, retracted)
	}
	retryRetract, err := service.RetractMessage(context.Background(), "usr_alice", conversation.ConversationID, first.MessageID)
	if err != nil || retryRetract.Status != MessageStatusRetracted {
		t.Fatalf("idempotent retract err=%v value=%+v", err, retryRetract)
	}
	if _, err := service.RetractMessage(context.Background(), "usr_bob", conversation.ConversationID, first.MessageID); !errors.Is(err, user.ErrPermissionDenied) {
		t.Fatalf("unauthorized retract err=%v", err)
	}
	historyAfterRetract, err := service.ListMessages(context.Background(), "usr_bob", conversation.ConversationID, 0, 0, 10)
	if err != nil || len(historyAfterRetract.Items) != 2 || historyAfterRetract.Items[0].Status != MessageStatusRetracted || historyAfterRetract.Items[0].Body != "" {
		t.Fatalf("history after retract err=%v page=%+v", err, historyAfterRetract)
	}
}

func TestConversationAccess(t *testing.T) {
	directory := newFakeDirectory(fakeUser("usr_alice", user.AccountNormal), fakeUser("usr_bob", user.AccountNormal), fakeUser("usr_other", user.AccountNormal))
	service := NewService(NewMemoryRepository(), directory, bus.NoopPublisher{}, nil)
	conversation, err := service.GetOrCreateConversation(context.Background(), "usr_alice", "usr_bob")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.ListMessages(context.Background(), "usr_other", conversation.ConversationID, 0, 0, 10); !errors.Is(err, ErrConversationAccess) {
		t.Fatalf("expected access denied, got %v", err)
	}
	if err := service.Ping(context.Background()); err != nil {
		t.Fatalf("ping: %v", err)
	}
	if err := service.Close(context.Background()); err != nil {
		t.Fatalf("close: %v", err)
	}
}

type fakeDirectory struct{ users map[string]user.User }

func newFakeDirectory(values ...user.User) *fakeDirectory {
	result := &fakeDirectory{users: make(map[string]user.User)}
	for _, value := range values {
		result.users[value.UserID] = value
	}
	return result
}

func fakeUser(id string, accountType user.AccountType) user.User {
	now := time.Now().UTC()
	return user.User{UserID: id, Username: id, AccountType: accountType, Status: user.StatusActive, Version: 1, CreatedAt: now, UpdatedAt: now}
}

func (d *fakeDirectory) Get(_ context.Context, userID string) (user.User, error) {
	value, ok := d.users[userID]
	if !ok {
		return user.User{}, user.ErrUserNotFound
	}
	return value, nil
}
func (d *fakeDirectory) CanMessage(ctx context.Context, senderID, recipientID string) (bool, error) {
	if senderID == recipientID {
		return false, user.ErrPermissionDenied
	}
	if _, err := d.Get(ctx, senderID); err != nil {
		return false, err
	}
	recipient, err := d.Get(ctx, recipientID)
	if err != nil {
		return false, err
	}
	if recipient.Status != user.StatusActive {
		return false, user.ErrUserDisabled
	}
	return true, nil
}
func (d *fakeDirectory) CheckPermission(ctx context.Context, userID string, permission user.Permission) (bool, error) {
	value, err := d.Get(ctx, userID)
	if err != nil {
		return false, err
	}
	if value.AccountType == user.AccountAdmin {
		return true, nil
	}
	switch value.AccountType {
	case user.AccountSystem:
		return permission == user.PermissionIMSingleRead || permission == user.PermissionIMSingleSend || permission == user.PermissionSystemNoticeSend, nil
	default:
		return permission == user.PermissionIMSingleRead || permission == user.PermissionIMSingleSend || permission == user.PermissionIMGroupRead || permission == user.PermissionIMGroupSend || permission == user.PermissionIMGroupManage, nil
	}
}
