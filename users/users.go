package users

import (
	"context"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

// ==================== 用户管理 ====================

// ListUsers 获取用户列表
func (s *Service) ListUsers(ctx context.Context) ([]types.User, error) {
	var result struct {
		Data []types.User `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/users", "GET", nil, &result)
	return result.Data, err
}

// CreateUser 创建用户
func (s *Service) CreateUser(ctx context.Context, user types.CreateUserRequest) (types.UserWithPassword, error) {
	var result struct {
		Data types.UserWithPassword `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/users", "POST", user, &result)
	return result.Data, err
}

// GetUser 获取特定用户
func (s *Service) GetUser(ctx context.Context, userID string) (types.User, error) {
	var result struct {
		Data types.User `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/users/"+userID, "GET", nil, &result)
	return result.Data, err
}

// UpdateUser 更新用户
func (s *Service) UpdateUser(ctx context.Context, userID string, user types.CreateUserRequest) (types.User, error) {
	var result struct {
		Data types.User `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/users/"+userID, "PUT", user, &result)
	return result.Data, err
}

// DeleteUser 删除用户
func (s *Service) DeleteUser(ctx context.Context, userID string) error {
	return s.caller.Call(ctx, "/api/v1/users/"+userID, "DELETE", nil, nil)
}

// GetUserByExtRelation 通过外部关系 ID 获取用户
func (s *Service) GetUserByExtRelation(ctx context.Context, extRelationID string) (types.UserByExtRelationInfo, error) {
	var result types.UserByExtRelationInfo
	err := s.caller.Call(ctx, "/api/v1/users/"+extRelationID+"/byExtRelation", "GET", nil, &result)
	return result, err
}

// DeleteUserByExtRelation 通过外部关系 ID 删除用户
func (s *Service) DeleteUserByExtRelation(ctx context.Context, extRelationID string) error {
	return s.caller.Call(ctx, "/api/v1/users/"+extRelationID+"/byExtRelation", "DELETE", nil, nil)
}

// CreateUserAuthenticationTokens 为用户创建认证令牌
func (s *Service) CreateUserAuthenticationTokens(ctx context.Context, extRelationID string, tokens types.UserAuthenticationTokensRequest) (types.AuthenticationToken, error) {
	var result struct {
		Data types.AuthenticationToken `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/users/"+extRelationID+"/authenticationTokens", "POST", tokens, &result)
	return result.Data, err
}

// CreateUserServerAuthenticationTokens 为用户创建服务器认证令牌
func (s *Service) CreateUserServerAuthenticationTokens(ctx context.Context, extRelationID string, serverID string, tokens types.UserAuthenticationTokensRequest) (types.AuthenticationToken, error) {
	var result struct {
		Data types.AuthenticationToken `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/users/"+extRelationID+"/serverAuthenticationTokens/"+serverID, "POST", tokens, &result)
	return result.Data, err
}

// ResetUserPasswordByExtRelation 通过外部关系 ID 重置用户密码
func (s *Service) ResetUserPasswordByExtRelation(ctx context.Context, extRelationID string, passwordData types.ResetUserPasswordRequest) (types.PasswordReset, error) {
	var result struct {
		Data types.PasswordReset `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/users/"+extRelationID+"/byExtRelation/resetPassword", "POST", passwordData, &result)
	return result.Data, err
}
