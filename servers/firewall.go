package servers

import (
	"context"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

// ==================== 服务器防火墙管理 ====================

// EnableServerFirewall 启用服务器防火墙
func (s *Service) EnableServerFirewall(ctx context.Context, serverID string, interfaceName string) (types.FirewallResponse, error) {
	var result types.FirewallResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/firewall/"+interfaceName+"/enable", "POST", nil, &result)
	return result, err
}

// DisableServerFirewall 禁用服务器防火墙
func (s *Service) DisableServerFirewall(ctx context.Context, serverID string, interfaceName string) (types.FirewallResponse, error) {
	var result types.FirewallResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/firewall/"+interfaceName+"/disable", "POST", nil, &result)
	return result, err
}

// GetServerFirewall 获取服务器防火墙配置
func (s *Service) GetServerFirewall(ctx context.Context, serverID string, interfaceName string) (types.FirewallInfo, error) {
	var result types.FirewallInfo
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/firewall/"+interfaceName, "GET", nil, &result)
	return result, err
}

// UpdateServerFirewall 更新服务器防火墙配置
func (s *Service) UpdateServerFirewall(ctx context.Context, serverID string, interfaceName string, config types.UpdateFirewallRequest) (types.FirewallResponse, error) {
	var result types.FirewallResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/firewall/"+interfaceName, "PUT", config, &result)
	return result, err
}

// ListServerFirewallRules 获取服务器防火墙规则
func (s *Service) ListServerFirewallRules(ctx context.Context, serverID string, interfaceName string) ([]types.FirewallRuleInfo, error) {
	var result struct {
		Data []types.FirewallRuleInfo `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/firewall/"+interfaceName+"/rules", "GET", nil, &result)
	return result.Data, err
}

// CreateServerFirewallRule 创建服务器防火墙规则
func (s *Service) CreateServerFirewallRule(ctx context.Context, serverID string, interfaceName string, rule types.FirewallRuleRequest) (types.FirewallResponse, error) {
	var result types.FirewallResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/firewall/"+interfaceName+"/rules", "POST", rule, &result)
	return result, err
}

// UpdateServerFirewallRule 更新服务器防火墙规则
func (s *Service) UpdateServerFirewallRule(ctx context.Context, serverID string, interfaceName string, rule types.FirewallRuleRequest) (types.FirewallResponse, error) {
	var result types.FirewallResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/firewall/"+interfaceName+"/rules", "PUT", rule, &result)
	return result, err
}

// DeleteServerFirewallRule 删除服务器防火墙规则
func (s *Service) DeleteServerFirewallRule(ctx context.Context, serverID string, interfaceName string) error {
	return s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/firewall/"+interfaceName+"/rules", "DELETE", nil, nil)
}

// UpdateNetworkWhitelist 更新服务器网络白名单
func (s *Service) UpdateNetworkWhitelist(ctx context.Context, serverID string, whitelist types.NetworkWhitelistRequest) (types.NetworkWhitelistInfo, error) {
	var result types.NetworkWhitelistInfo
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/networkWhitelist", "POST", whitelist, &result)
	return result, err
}

// GetNetworkWhitelist 获取服务器网络白名单
func (s *Service) GetNetworkWhitelist(ctx context.Context, serverID string) (types.NetworkWhitelistInfo, error) {
	var result types.NetworkWhitelistInfo
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/networkWhitelist", "GET", nil, &result)
	return result, err
}

// UpdateIPv4Quantity 更新服务器 IPv4 数量
func (s *Service) UpdateIPv4Quantity(ctx context.Context, serverID string, quantity int) (types.UpdateIPv4QuantityResponse, error) {
	data := types.IPv4QtyRequest{Quantity: quantity}
	var result types.UpdateIPv4QuantityResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/ipv4Qty", "PUT", data, &result)
	return result, err
}
