package ipblocks

import (
	"context"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

// ==================== IP 块管理 ====================

// GetIPBlocks 获取 IP 块列表
func (s *Service) ListIPBlocks(ctx context.Context) ([]types.IPBlockInfo, error) {
	var result struct {
		Data []types.IPBlockInfo `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/connectivity/ipblocks", "GET", nil, &result)
	return result.Data, err
}

// CreateIPBlock 创建 IP 块
func (s *Service) CreateIPBlock(ctx context.Context, ipBlock types.CreateIPBlockRequest) (types.IPBlockInfo, error) {
	var result types.IPBlockResponse
	err := s.caller.Call(ctx, "/api/v1/connectivity/ipblocks", "POST", ipBlock, &result)
	return result.Data, err
}

// GetIPBlock 获取特定 IP 块
func (s *Service) GetIPBlock(ctx context.Context, blockID string) (types.IPBlockInfo, error) {
	var result types.IPBlockResponse
	err := s.caller.Call(ctx, "/api/v1/connectivity/ipblocks/"+blockID, "GET", nil, &result)
	return result.Data, err
}

// UpdateIPBlock 更新 IP 块
func (s *Service) UpdateIPBlock(ctx context.Context, blockID string, ipBlock types.CreateIPBlockRequest) (types.IPBlockInfo, error) {
	var result types.IPBlockResponse
	err := s.caller.Call(ctx, "/api/v1/connectivity/ipblocks/"+blockID, "PUT", ipBlock, &result)
	return result.Data, err
}

// DeleteIPBlock 删除 IP 块
func (s *Service) DeleteIPBlock(ctx context.Context, blockID string) error {
	return s.caller.Call(ctx, "/api/v1/connectivity/ipblocks/"+blockID, "DELETE", nil, nil)
}

// GetIPBlockIPv4 获取 IP 块的 IPv4 地址列表
func (s *Service) ListIPBlockIPv4(ctx context.Context, blockID string) ([]types.IPv4Info, error) {
	var result struct {
		Data []types.IPv4Info `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/connectivity/ipblocks/"+blockID+"/ipv4", "GET", nil, &result)
	return result.Data, err
}

// CreateIPBlockIPv4 在 IP 块中创建 IPv4 地址
func (s *Service) CreateIPBlockIPv4(ctx context.Context, blockID string, ipv4 types.CreateIPv4Request) (types.IPv4Response, error) {
	var result types.IPv4Response
	err := s.caller.Call(ctx, "/api/v1/connectivity/ipblocks/"+blockID+"/ipv4", "POST", ipv4, &result)
	return result, err
}

// UpdateIPBlockIPv4 更新 IP 块中的 IPv4 地址
func (s *Service) UpdateIPBlockIPv4(ctx context.Context, blockID string, ipv4 types.CreateIPv4Request) (types.IPv4Response, error) {
	var result types.IPv4Response
	err := s.caller.Call(ctx, "/api/v1/connectivity/ipblocks/"+blockID+"/ipv4", "PUT", ipv4, &result)
	return result, err
}

// DeleteIPBlockIPv4 删除 IP 块中的 IPv4 地址
func (s *Service) DeleteIPBlockIPv4(ctx context.Context, blockID string) error {
	return s.caller.Call(ctx, "/api/v1/connectivity/ipblocks/"+blockID+"/ipv4", "DELETE", nil, nil)
}
