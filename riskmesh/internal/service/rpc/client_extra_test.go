package rpc

import (
	"context"
	"net"
	"testing"

	imv1 "github.com/riskmesh/riskmesh/gen/im/v1"
	userv1 "github.com/riskmesh/riskmesh/gen/user/v1"
	"github.com/riskmesh/riskmesh/internal/service/im"
	"github.com/riskmesh/riskmesh/internal/service/user"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

func TestUserClientAdapter(t *testing.T) {
	repository := user.NewMemoryRepository()
	service := user.NewService(repository, repository, bus.NoopPublisher{})
	admin, err := service.Create(t.Context(), user.CreateUserInput{Username: "admin", AccountType: user.AccountAdmin})
	if err != nil {
		t.Fatal(err)
	}
	normal, err := service.Create(t.Context(), user.CreateUserInput{Username: "alice", AccountType: user.AccountNormal})
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	userv1.RegisterUserServiceServer(server, NewUserServer(service))
	listener := bufconn.Listen(1024 * 1024)
	go func() { _ = server.Serve(listener) }()
	defer server.Stop()
	connection := newBufconnClient(t, listener, "user-client")
	client := &UserClient{conn: connection, client: userv1.NewUserServiceClient(connection)}

	got, err := client.Get(t.Context(), normal.UserID)
	if err != nil || got.Username != "alice" {
		t.Fatalf("get=%+v err=%v", got, err)
	}
	got, err = client.GetByUsername(t.Context(), "alice")
	if err != nil || got.UserID != normal.UserID {
		t.Fatalf("get by username=%+v err=%v", got, err)
	}
	page, err := client.List(t.Context(), user.ListOptions{Limit: 10})
	if err != nil || len(page.Items) != 2 {
		t.Fatalf("list=%+v err=%v", page, err)
	}
	allowed, err := client.CheckPermission(t.Context(), admin.UserID, user.PermissionUserManage)
	if err != nil || !allowed {
		t.Fatalf("permission allowed=%v err=%v", allowed, err)
	}
	allowed, err = client.CanMessage(t.Context(), admin.UserID, normal.UserID)
	if err != nil || !allowed {
		t.Fatalf("can message allowed=%v err=%v", allowed, err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("close user client: %v", err)
	}
}

func TestIMClientAdapter(t *testing.T) {
	users := user.NewMemoryRepository()
	userService := user.NewService(users, users, bus.NoopPublisher{})
	alice, err := userService.Create(t.Context(), user.CreateUserInput{Username: "alice", AccountType: user.AccountNormal})
	if err != nil {
		t.Fatal(err)
	}
	bob, err := userService.Create(t.Context(), user.CreateUserInput{Username: "bob", AccountType: user.AccountNormal})
	if err != nil {
		t.Fatal(err)
	}
	system, err := userService.Create(t.Context(), user.CreateUserInput{Username: "risk", AccountType: user.AccountSystem})
	if err != nil {
		t.Fatal(err)
	}
	imService := im.NewService(im.NewMemoryRepository(), userService, bus.NoopPublisher{}, nil)
	server := grpc.NewServer()
	imv1.RegisterIMServiceServer(server, NewIMServer(imService))
	listener := bufconn.Listen(1024 * 1024)
	go func() { _ = server.Serve(listener) }()
	defer server.Stop()
	connection := newBufconnClient(t, listener, "im-client")
	client := &IMClient{conn: connection, client: imv1.NewIMServiceClient(connection)}

	conversation, err := client.GetOrCreateConversation(t.Context(), alice.UserID, bob.UserID)
	if err != nil || conversation.ConversationID == "" {
		t.Fatalf("conversation=%+v err=%v", conversation, err)
	}
	message, err := client.SendMessage(t.Context(), im.SendMessageInput{ConversationID: conversation.ConversationID, SenderUserID: alice.UserID, RecipientUserID: bob.UserID, ClientMessageID: "client-1", Body: "hello"})
	if err != nil || message.ServerSeq != 1 {
		t.Fatalf("message=%+v err=%v", message, err)
	}
	conversations, err := client.ListConversations(t.Context(), alice.UserID, "", 10)
	if err != nil || len(conversations.Items) != 1 {
		t.Fatalf("conversations=%+v err=%v", conversations, err)
	}
	messages, err := client.ListMessages(t.Context(), bob.UserID, conversation.ConversationID, 0, 0, 10)
	if err != nil || len(messages.Items) != 1 || messages.Items[0].Body != "hello" {
		t.Fatalf("messages=%+v err=%v", messages, err)
	}
	cursor, err := client.MarkRead(t.Context(), bob.UserID, conversation.ConversationID, 99)
	if err != nil || cursor.LastReadSeq != 1 {
		t.Fatalf("cursor=%+v err=%v", cursor, err)
	}
	notice, err := client.SendSystemNotice(t.Context(), im.SendMessageInput{SenderUserID: system.UserID, RecipientUserID: alice.UserID, Body: "notice"})
	if err != nil || notice.Type != im.MessageSystemNotice {
		t.Fatalf("notice=%+v err=%v", notice, err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("close IM client: %v", err)
	}
}

func newBufconnClient(t *testing.T, listener *bufconn.Listener, name string) *grpc.ClientConn {
	t.Helper()
	connection, err := grpc.NewClient("passthrough:///"+name, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatalf("dial %s: %v", name, err)
	}
	return connection
}
