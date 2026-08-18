package im

import (
	"errors"
	"testing"

	"github.com/riskmesh/riskmesh/internal/service/user"
	"github.com/riskmesh/riskmesh/pkg/bus"
)

func TestGroupLifecycleAndMessageDelivery(t *testing.T) {
	repository := NewMemoryRepository()
	directory := newFakeDirectory(
		fakeUser("usr_alice", user.AccountNormal),
		fakeUser("usr_bob", user.AccountNormal),
		fakeUser("usr_carol", user.AccountNormal),
	)
	service := NewService(repository, directory, bus.NoopPublisher{}, nil)

	detail, err := service.CreateGroup(t.Context(), "usr_alice", CreateGroupInput{Name: "Risk Team", Description: "alerts", MemberIDs: []string{"usr_bob"}})
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	if detail.Group.MemberCount != 2 || len(detail.Members) != 2 {
		t.Fatalf("group members=%+v", detail)
	}

	conversation, err := service.GetGroupConversation(t.Context(), "usr_bob", detail.Group.GroupID)
	if err != nil {
		t.Fatalf("get group conversation: %v", err)
	}
	if conversation.Kind != ConversationGroup || conversation.GroupID != detail.Group.GroupID {
		t.Fatalf("conversation=%+v", conversation)
	}

	sent, err := service.SendMessage(t.Context(), SendMessageInput{ConversationID: conversation.ConversationID, SenderUserID: "usr_alice", Type: MessageText, Body: "risk alert"})
	if err != nil {
		t.Fatalf("send group message: %v", err)
	}
	if sent.ServerSeq != 1 || sent.GroupID != detail.Group.GroupID || sent.RecipientUserID != "" {
		t.Fatalf("message=%+v", sent)
	}
	history, err := service.ListMessages(t.Context(), "usr_bob", conversation.ConversationID, 0, 0, 20)
	if err != nil || len(history.Items) != 1 || history.Items[0].Body != "risk alert" {
		t.Fatalf("history err=%v page=%+v", err, history)
	}
	aliceHistory, err := service.ListMessages(t.Context(), "usr_alice", conversation.ConversationID, 0, 0, 20)
	if err != nil || len(aliceHistory.Items) != 1 || aliceHistory.Items[0].Read || aliceHistory.Items[0].Status != MessageStatusSent {
		t.Fatalf("sender should initially see delivered group message: err=%v page=%+v", err, aliceHistory)
	}
	if _, err := service.MarkRead(t.Context(), "usr_bob", conversation.ConversationID, 1); err != nil {
		t.Fatalf("mark group read: %v", err)
	}
	aliceHistory, err = service.ListMessages(t.Context(), "usr_alice", conversation.ConversationID, 0, 0, 20)
	if err != nil || len(aliceHistory.Items) != 1 || !aliceHistory.Items[0].Read || aliceHistory.Items[0].Status != MessageStatusRead {
		t.Fatalf("sender did not see group message as read: err=%v page=%+v", err, aliceHistory)
	}

	if _, err := service.AddGroupMembers(t.Context(), "usr_alice", detail.Group.GroupID, []string{"usr_carol"}); err != nil {
		t.Fatalf("add member: %v", err)
	}
	groups, err := service.ListGroups(t.Context(), "usr_carol", "", 20)
	if err != nil || len(groups.Items) != 1 || groups.Items[0].GroupID != detail.Group.GroupID {
		t.Fatalf("groups err=%v page=%+v", err, groups)
	}
	if _, err := service.RemoveGroupMember(t.Context(), "usr_alice", detail.Group.GroupID, "usr_bob"); err != nil {
		t.Fatalf("remove member: %v", err)
	}
	if _, err := service.GetGroup(t.Context(), "usr_bob", detail.Group.GroupID); !errors.Is(err, ErrGroupAccess) {
		t.Fatalf("removed member access err=%v", err)
	}
}
