package rpc

import (
	"context"
	"net"
	"testing"

	imv1 "github.com/riskmesh/riskmesh/gen/im/v1"
	"github.com/riskmesh/riskmesh/internal/service/im"
	"github.com/riskmesh/riskmesh/internal/service/user"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

func TestIMGRPCAllMessageTypesQuality(t *testing.T) {
	users := user.NewMemoryRepository()
	userService := user.NewService(users, users, bus.NoopPublisher{})
	alice, err := userService.Create(t.Context(), user.CreateUserInput{Username: "quality-alice", AccountType: user.AccountNormal})
	if err != nil {
		t.Fatal(err)
	}
	bob, err := userService.Create(t.Context(), user.CreateUserInput{Username: "quality-bob", AccountType: user.AccountNormal})
	if err != nil {
		t.Fatal(err)
	}
	system, err := userService.Create(t.Context(), user.CreateUserInput{Username: "quality-risk", AccountType: user.AccountSystem})
	if err != nil {
		t.Fatal(err)
	}
	imService := im.NewService(im.NewMemoryRepository(), userService, bus.NoopPublisher{}, nil)
	grpcServer := grpc.NewServer()
	imv1.RegisterIMServiceServer(grpcServer, NewIMServer(imService))
	listener := bufconn.Listen(1024 * 1024)
	go func() { _ = grpcServer.Serve(listener) }()
	defer grpcServer.Stop()
	connection, err := grpc.NewClient("passthrough:///im-quality", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	client := &IMClient{conn: connection, client: imv1.NewIMServiceClient(connection)}

	conversation, err := client.GetOrCreateConversation(t.Context(), alice.UserID, bob.UserID)
	if err != nil {
		t.Fatal(err)
	}
	var quoteTarget string
	type qualityRPCMessage struct {
		typeValue im.MessageType
		build     func(string) im.SendMessageInput
	}
	cases := []qualityRPCMessage{
		{typeValue: im.MessageText, build: func(string) im.SendMessageInput {
			return im.SendMessageInput{Type: im.MessageText, Body: "rpc hello Bob", Content: im.MessageContent{Text: "rpc hello Bob"}, Mentions: []im.MessageMention{{UserID: bob.UserID, Start: 10, Length: 3}}}
		}},
		{typeValue: im.MessageVoice, build: func(string) im.SendMessageInput {
			return im.SendMessageInput{Type: im.MessageVoice, Content: im.MessageContent{URL: "https://cdn.example/rpc.ogg", MIMEType: "audio/ogg", DurationMS: 1000}}
		}},
		{typeValue: im.MessageImage, build: func(string) im.SendMessageInput {
			return im.SendMessageInput{Type: im.MessageImage, Content: im.MessageContent{URL: "https://cdn.example/rpc.webp", Width: 100, Height: 80}}
		}},
		{typeValue: im.MessageVideo, build: func(string) im.SendMessageInput {
			return im.SendMessageInput{Type: im.MessageVideo, Content: im.MessageContent{URL: "https://cdn.example/rpc.mp4", DurationMS: 2000}}
		}},
		{typeValue: im.MessageRichText, build: func(string) im.SendMessageInput {
			return im.SendMessageInput{Type: im.MessageRichText, Content: im.MessageContent{Text: "rpc rich Bob", HTML: "<p>rpc rich <b>Bob</b></p>"}, Mentions: []im.MessageMention{{UserID: bob.UserID, Start: 9, Length: 3}}}
		}},
		{typeValue: im.MessageQuote, build: func(replyTo string) im.SendMessageInput {
			return im.SendMessageInput{Type: im.MessageQuote, Body: "rpc quote", Content: im.MessageContent{Text: "rpc quote", Quote: &im.MessageQuoteContent{MessageID: replyTo}}, ReplyToMessageID: replyTo}
		}},
	}
	for index, testCase := range cases {
		input := testCase.build(quoteTarget)
		input.ConversationID = conversation.ConversationID
		input.SenderUserID = alice.UserID
		input.RecipientUserID = bob.UserID
		input.ClientMessageID = "rpc-quality-" + string(rune('a'+index))
		value, err := client.SendMessage(t.Context(), input)
		if err != nil || value.Type != testCase.typeValue || value.ServerSeq != int64(index+1) || value.Category != im.MessageCategoryNormal {
			t.Fatalf("send %s value=%+v err=%v", testCase.typeValue, value, err)
		}
		if err := value.Validate(); err != nil {
			t.Fatalf("rpc %s invalid: %v", testCase.typeValue, err)
		}
		if testCase.typeValue == im.MessageText {
			quoteTarget = value.MessageID
		}
	}
	for index, typeValue := range []im.MessageType{im.MessageSystemNotice, im.MessageNotificationFriendRequest, im.MessageNotificationFriendAccepted, im.MessageNotificationSystem} {
		value, err := client.SendSystemNotice(t.Context(), im.SendMessageInput{SenderUserID: system.UserID, RecipientUserID: alice.UserID, Type: typeValue, Content: im.MessageContent{Notification: &im.MessageNotification{Kind: "rpc." + string(typeValue), Body: "rpc notification"}}, ClientMessageID: "rpc-notice-" + string(rune('a'+index))})
		if err != nil || value.Type != typeValue || value.ServerSeq != int64(index+1) || value.Category != im.MessageCategoryNotification || value.Content.Notification == nil {
			t.Fatalf("send notification %s value=%+v err=%v", typeValue, value, err)
		}
	}
	history, err := client.ListMessages(t.Context(), bob.UserID, conversation.ConversationID, 0, 0, 20)
	if err != nil || len(history.Items) != len(cases) {
		t.Fatalf("rpc history=%+v err=%v", history, err)
	}
	for index, testCase := range cases {
		if history.Items[index].Type != testCase.typeValue {
			t.Fatalf("rpc history item[%d]=%+v", index, history.Items[index])
		}
	}
}

func TestIMGRPCPreservesGroupRoutingMetadata(t *testing.T) {
	users := user.NewMemoryRepository()
	userService := user.NewService(users, users, bus.NoopPublisher{})
	alice, err := userService.Create(t.Context(), user.CreateUserInput{Username: "group-alice", AccountType: user.AccountNormal})
	if err != nil {
		t.Fatal(err)
	}
	bob, err := userService.Create(t.Context(), user.CreateUserInput{Username: "group-bob", AccountType: user.AccountNormal})
	if err != nil {
		t.Fatal(err)
	}
	imService := im.NewService(im.NewMemoryRepository(), userService, bus.NoopPublisher{}, nil)
	detail, err := imService.CreateGroup(t.Context(), alice.UserID, im.CreateGroupInput{Name: "Routing Group", MemberIDs: []string{bob.UserID}})
	if err != nil {
		t.Fatal(err)
	}
	conversation, err := imService.GetGroupConversation(t.Context(), alice.UserID, detail.Group.GroupID)
	if err != nil {
		t.Fatal(err)
	}

	server := grpc.NewServer()
	imv1.RegisterIMServiceServer(server, NewIMServer(imService))
	listener := bufconn.Listen(1024 * 1024)
	go func() { _ = server.Serve(listener) }()
	defer server.Stop()
	connection := newBufconnClient(t, listener, "im-group-routing")
	defer connection.Close()
	client := &IMClient{conn: connection, client: imv1.NewIMServiceClient(connection)}

	gotConversation, err := client.GetConversation(t.Context(), conversation.ConversationID)
	if err != nil || gotConversation.Kind != im.ConversationGroup || gotConversation.GroupID != detail.Group.GroupID || len(gotConversation.ParticipantIDs) != 2 {
		t.Fatalf("group conversation=%+v err=%v", gotConversation, err)
	}
	message, err := client.SendMessage(t.Context(), im.SendMessageInput{ConversationID: conversation.ConversationID, SenderUserID: alice.UserID, Body: "group routing"})
	if err != nil || message.GroupID != detail.Group.GroupID || len(message.AudienceUserIDs) != 0 {
		t.Fatalf("group message=%+v err=%v", message, err)
	}
}
