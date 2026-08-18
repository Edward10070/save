package rpc

import (
	"context"
	"time"

	userv1 "github.com/riskmesh/riskmesh/gen/user/v1"
	"github.com/riskmesh/riskmesh/internal/service/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type UserClient struct {
	conn   *grpc.ClientConn
	client userv1.UserServiceClient
}

func DialUser(ctx context.Context, address string) (*UserClient, error) {
	dialCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(dialCtx, address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		return nil, err
	}
	return &UserClient{conn: conn, client: userv1.NewUserServiceClient(conn)}, nil
}

func (c *UserClient) Close() error { return c.conn.Close() }

func (c *UserClient) Get(ctx context.Context, userID string) (user.User, error) {
	response, err := c.client.GetUser(ctx, &userv1.GetUserRequest{UserId: userID})
	if err != nil {
		return user.User{}, err
	}
	return fromProtoUser(response.GetUser())
}

func (c *UserClient) GetByUsername(ctx context.Context, username string) (user.User, error) {
	response, err := c.client.GetUserByUsername(ctx, &userv1.GetUserByUsernameRequest{Username: username})
	if err != nil {
		return user.User{}, err
	}
	return fromProtoUser(response.GetUser())
}

func (c *UserClient) List(ctx context.Context, options user.ListOptions) (user.UserPage, error) {
	response, err := c.client.ListUsers(ctx, &userv1.ListUsersRequest{AccountType: string(options.AccountType), Status: string(options.Status), Limit: int32(options.Limit), Cursor: options.Cursor})
	if err != nil {
		return user.UserPage{}, err
	}
	items := make([]user.User, 0, len(response.GetItems()))
	for _, value := range response.GetItems() {
		item, err := fromProtoUser(value)
		if err != nil {
			return user.UserPage{}, err
		}
		items = append(items, item)
	}
	return user.UserPage{Items: items, NextCursor: response.GetNextCursor()}, nil
}

func (c *UserClient) CheckPermission(ctx context.Context, userID string, permission user.Permission) (bool, error) {
	response, err := c.client.CheckPermission(ctx, &userv1.CheckPermissionRequest{UserId: userID, Permission: string(permission)})
	if err != nil {
		return false, err
	}
	return response.GetAllowed(), nil
}

func (c *UserClient) CanMessage(ctx context.Context, senderID, recipientID string) (bool, error) {
	response, err := c.client.CanMessage(ctx, &userv1.CanMessageRequest{SenderUserId: senderID, RecipientUserId: recipientID})
	if err != nil {
		return false, err
	}
	return response.GetAllowed(), nil
}

func fromProtoUser(value *userv1.User) (user.User, error) {
	if value == nil {
		return user.User{}, user.ErrUserNotFound
	}
	createdAt, err := time.Parse(time.RFC3339Nano, value.GetCreatedAt())
	if err != nil {
		return user.User{}, err
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, value.GetUpdatedAt())
	if err != nil {
		return user.User{}, err
	}
	permissions := make([]user.Permission, 0, len(value.GetPermissionGrants()))
	for _, permission := range value.GetPermissionGrants() {
		permissions = append(permissions, user.Permission(permission))
	}
	return user.User{UserID: value.GetUserId(), Username: value.GetUsername(), Email: value.GetEmail(), DisplayName: value.GetDisplayName(), AccountType: user.AccountType(value.GetAccountType()), Status: user.Status(value.GetStatus()), RoleIDs: value.GetRoleIds(), PermissionGrants: permissions, SourceService: value.GetSourceService(), PasswordConfigured: value.GetPasswordConfigured(), Version: value.GetVersion(), CreatedAt: createdAt, UpdatedAt: updatedAt}, nil
}
