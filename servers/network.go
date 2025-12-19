package servers

import (
	"context"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

// ==================== 服务器网络管理 ====================

// AddIPv4 添加 IPv4
func (s *Service) AddIPv4(ctx context.Context, serverID string, ipList []string) (types.IPv4Response, error) {
	data := types.IPv4Request{IP: ipList}
	var result types.IPv4Response
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/ipv4", "POST", data, &result)
	return result, err
}

// DeleteIPv4 删除 IPv4
func (s *Service) DeleteIPv4(ctx context.Context, serverID string, ipv4 []string) (types.IPv4Response, error) {
	data := types.IPv4Request{IP: ipv4}
	var result types.IPv4Response
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/ipv4", "DELETE", data, &result)
	return result, err
}

// UpdateIPv6Subnet 更新 IPv6 子网
func (s *Service) UpdateIPv6Subnet(ctx context.Context, serverID string, ipv6 []string) (types.IPv6Response, error) {
	data := types.IPv6Request{IPv6: ipv6}
	var result types.IPv6Response
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/network/ipv6", "POST", data, &result)
	return result, err
}
