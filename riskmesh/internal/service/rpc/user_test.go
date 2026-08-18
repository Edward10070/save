package rpc

import (
	"context"
	"net"
	"testing"

	userv1 "github.com/riskmesh/riskmesh/gen/user/v1"
	"github.com/riskmesh/riskmesh/internal/service/user"
	"github.com/riskmesh/riskmesh/pkg/bus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

func TestUserGRPCQueries(t *testing.T) {
	repository := user.NewMemoryRepository()
	service := user.NewService(repository, repository, bus.NoopPublisher{})
	admin, err := service.Create(t.Context(), user.CreateUserInput{Username: "admin", AccountType: user.AccountAdmin})
	if err != nil {
		t.Fatalf("create admin: %v", err)
	}
	normal, err := service.Create(t.Context(), user.CreateUserInput{Username: "alice", AccountType: user.AccountNormal})
	if err != nil {
		t.Fatalf("create normal: %v", err)
	}

	grpcServer := grpc.NewServer()
	userv1.RegisterUserServiceServer(grpcServer, NewUserServer(service))
	listener := bufconn.Listen(1024 * 1024)
	go func() { _ = grpcServer.Serve(listener) }()
	defer grpcServer.Stop()

	connection, err := grpc.NewClient("passthrough:///bufnet", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatalf("dial bufconn: %v", err)
	}
	defer connection.Close()
	client := userv1.NewUserServiceClient(connection)

	response, err := client.GetUser(t.Context(), &userv1.GetUserRequest{UserId: normal.UserID})
	if err != nil || response.GetUser().GetUsername() != "alice" {
		t.Fatalf("get user response=%+v err=%v", response, err)
	}
	permission, err := client.CheckPermission(t.Context(), &userv1.CheckPermissionRequest{UserId: normal.UserID, Permission: string(user.PermissionIMSingleSend)})
	if err != nil || !permission.GetAllowed() {
		t.Fatalf("check permission response=%+v err=%v", permission, err)
	}
	allowed, err := client.CanMessage(t.Context(), &userv1.CanMessageRequest{SenderUserId: admin.UserID, RecipientUserId: normal.UserID})
	if err != nil || !allowed.GetAllowed() {
		t.Fatalf("can message response=%+v err=%v", allowed, err)
	}
}
