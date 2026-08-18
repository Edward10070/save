package rpc

import (
	"context"
	"net"
	"strings"
	"testing"

	imv1 "github.com/riskmesh/riskmesh/gen/im/v1"
	"github.com/riskmesh/riskmesh/internal/service/im"
	"github.com/riskmesh/riskmesh/internal/service/user"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

func TestIMGRPCConversationAndMessage(t *testing.T) {
	userRepository := user.NewMemoryRepository()
	userService := user.NewService(userRepository, userRepository, bus.NoopPublisher{})
	alice, err := userService.Create(t.Context(), user.CreateUserInput{Username: "alice", AccountType: user.AccountNormal})
	if err != nil {
		t.Fatal(err)
	}
	bob, err := userService.Create(t.Context(), user.CreateUserInput{Username: "bob", AccountType: user.AccountNormal})
	if err != nil {
		t.Fatal(err)
	}
	imService := im.NewService(im.NewMemoryRepository(), userService, bus.NoopPublisher{}, nil)
	grpcServer := grpc.NewServer()
	imv1.RegisterIMServiceServer(grpcServer, NewIMServer(imService))
	listener := bufconn.Listen(1024 * 1024)
	go func() { _ = grpcServer.Serve(listener) }()
	defer grpcServer.Stop()
	connection, err := grpc.NewClient("passthrough:///im-bufnet", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	client := imv1.NewIMServiceClient(connection)
	conversation, err := client.GetOrCreateConversation(t.Context(), &imv1.GetOrCreateConversationRequest{ActorUserId: alice.UserID, RecipientUserId: bob.UserID})
	if err != nil {
		t.Fatal(err)
	}
	sent, err := client.SendMessage(t.Context(), &imv1.SendMessageRequest{ActorUserId: alice.UserID, ConversationId: conversation.GetConversation().GetConversationId(), Body: "rpc hello", ClientMessageId: "rpc-1"})
	if err != nil || sent.GetMessage().GetServerSeq() != 1 {
		t.Fatalf("send response=%+v err=%v", sent, err)
	}
	media, err := client.SendMessage(t.Context(), &imv1.SendMessageRequest{ActorUserId: alice.UserID, ConversationId: conversation.GetConversation().GetConversationId(), Type: "IMAGE", ContentJson: `{"url":"https://cdn.example/image.webp","width":32,"height":32}`, MentionsJson: `[{"userId":"` + bob.UserID + `","start":0,"length":3}]`})
	if err != nil || media.GetMessage().GetType() != "IMAGE" || !strings.Contains(media.GetMessage().GetContentJson(), "image.webp") {
		t.Fatalf("media response=%+v err=%v", media, err)
	}
	history, err := client.ListMessages(t.Context(), &imv1.ListMessagesRequest{ActorUserId: bob.UserID, ConversationId: conversation.GetConversation().GetConversationId()})
	if err != nil || len(history.GetItems()) != 2 || history.GetItems()[0].GetBody() != "rpc hello" || history.GetItems()[1].GetType() != "IMAGE" {
		t.Fatalf("history response=%+v err=%v", history, err)
	}
	read, err := client.MarkRead(t.Context(), &imv1.MarkReadRequest{ActorUserId: bob.UserID, ConversationId: conversation.GetConversation().GetConversationId(), Sequence: 2})
	if err != nil || read.GetCursor().GetLastReadSeq() != 2 {
		t.Fatalf("read response=%+v err=%v", read, err)
	}
	retracted, err := client.RetractMessage(t.Context(), &imv1.RetractMessageRequest{ActorUserId: alice.UserID, ConversationId: conversation.GetConversation().GetConversationId(), MessageId: sent.GetMessage().GetMessageId()})
	if err != nil || retracted.GetMessage().GetStatus() != "RETRACTED" || retracted.GetMessage().GetBody() != "" {
		t.Fatalf("retract response=%+v err=%v", retracted, err)
	}
}
