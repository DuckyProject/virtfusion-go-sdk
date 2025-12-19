package sshkeys

import (
	"context"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

// ==================== SSH 密钥管理 ====================

// ListSSHKeys 获取 SSH 密钥列表
func (s *Service) ListSSHKeys(ctx context.Context) ([]types.SSHKeyInfo, error) {
	var result struct {
		Data []types.SSHKeyInfo `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/ssh_keys", "GET", nil, &result)
	return result.Data, err
}

// CreateSSHKey 创建 SSH 密钥
func (s *Service) CreateSSHKey(ctx context.Context, key types.CreateSSHKeyRequest) (types.SSHKeyInfo, error) {
	var result types.SSHKeyResponse
	err := s.caller.Call(ctx, "/api/v1/ssh_keys", "POST", key, &result)
	return result.Data, err
}

// GetSSHKey 获取特定 SSH 密钥
func (s *Service) GetSSHKey(ctx context.Context, keyID string) (types.SSHKeyInfo, error) {
	var result types.SSHKeyResponse
	err := s.caller.Call(ctx, "/api/v1/ssh_keys/"+keyID, "GET", nil, &result)
	return result.Data, err
}

// UpdateSSHKey 更新 SSH 密钥
func (s *Service) UpdateSSHKey(ctx context.Context, keyID string, key types.CreateSSHKeyRequest) (types.SSHKeyInfo, error) {
	var result types.SSHKeyResponse
	err := s.caller.Call(ctx, "/api/v1/ssh_keys/"+keyID, "PUT", key, &result)
	return result.Data, err
}

// DeleteSSHKey 删除 SSH 密钥
func (s *Service) DeleteSSHKey(ctx context.Context, keyID string) error {
	return s.caller.Call(ctx, "/api/v1/ssh_keys/"+keyID, "DELETE", nil, nil)
}

// ListSSHKeysByUser 获取用户的 SSH 密钥列表
func (s *Service) ListSSHKeysByUser(ctx context.Context, userID string) ([]types.SSHKeyInfo, error) {
	var result struct {
		Data []types.SSHKeyInfo `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/ssh_keys/user/"+userID, "GET", nil, &result)
	return result.Data, err
}
