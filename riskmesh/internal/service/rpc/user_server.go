package rpc

import (
	"context"
	"errors"

	userv1 "github.com/riskmesh/riskmesh/gen/user/v1"
	"github.com/riskmesh/riskmesh/internal/service/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserServer struct {
	userv1.UnimplementedUserServiceServer
	service *user.Service
}

func NewUserServer(service *user.Service) *UserServer { return &UserServer{service: service} }

func (s *UserServer) GetUser(ctx context.Context, request *userv1.GetUserRequest) (*userv1.GetUserResponse, error) {
	value, err := s.service.Get(ctx, request.GetUserId())
	if err != nil {
		return nil, userStatus(err)
	}
	return &userv1.GetUserResponse{User: toProtoUser(value)}, nil
}

func (s *UserServer) GetUserByUsername(ctx context.Context, request *userv1.GetUserByUsernameRequest) (*userv1.GetUserByUsernameResponse, error) {
	value, err := s.service.GetByUsername(ctx, request.GetUsername())
	if err != nil {
		return nil, userStatus(err)
	}
	return &userv1.GetUserByUsernameResponse{User: toProtoUser(value)}, nil
}

func (s *UserServer) ListUsers(ctx context.Context, request *userv1.ListUsersRequest) (*userv1.ListUsersResponse, error) {
	page, err := s.service.List(ctx, user.ListOptions{AccountType: user.AccountType(request.GetAccountType()), Status: user.Status(request.GetStatus()), Limit: int(request.GetLimit()), Cursor: request.GetCursor()})
	if err != nil {
		return nil, userStatus(err)
	}
	items := make([]*userv1.User, 0, len(page.Items))
	for _, value := range page.Items {
		items = append(items, toProtoUser(value))
	}
	return &userv1.ListUsersResponse{Items: items, NextCursor: page.NextCursor}, nil
}

func (s *UserServer) CheckPermission(ctx context.Context, request *userv1.CheckPermissionRequest) (*userv1.CheckPermissionResponse, error) {
	allowed, err := s.service.CheckPermission(ctx, request.GetUserId(), user.Permission(request.GetPermission()))
	if err != nil {
		return nil, userStatus(err)
	}
	return &userv1.CheckPermissionResponse{Allowed: allowed}, nil
}

func (s *UserServer) CanMessage(ctx context.Context, request *userv1.CanMessageRequest) (*userv1.CanMessageResponse, error) {
	allowed, err := s.service.CanMessage(ctx, request.GetSenderUserId(), request.GetRecipientUserId())
	if err != nil {
		return nil, userStatus(err)
	}
	return &userv1.CanMessageResponse{Allowed: allowed}, nil
}

func toProtoUser(value user.User) *userv1.User {
	return &userv1.User{UserId: value.UserID, Username: value.Username, Email: value.Email, DisplayName: value.DisplayName, AccountType: string(value.AccountType), Status: string(value.Status), RoleIds: value.RoleIDs, PermissionGrants: permissionsToStrings(value.PermissionGrants), SourceService: value.SourceService, PasswordConfigured: value.PasswordConfigured, Version: value.Version, CreatedAt: value.CreatedAt.UTC().Format("2006-01-02T15:04:05.999999999Z07:00"), UpdatedAt: value.UpdatedAt.UTC().Format("2006-01-02T15:04:05.999999999Z07:00")}
}

func permissionsToStrings(values []user.Permission) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, string(value))
	}
	return result
}

func userStatus(err error) error {
	switch {
	case errors.Is(err, user.ErrUserNotFound), errors.Is(err, user.ErrRoleNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, user.ErrInvalidUser), errors.Is(err, user.ErrInvalidRole):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, user.ErrPermissionDenied), errors.Is(err, user.ErrUserDisabled):
		return status.Error(codes.PermissionDenied, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
