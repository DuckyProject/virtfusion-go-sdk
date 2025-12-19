package dns

import (
	"context"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

// ==================== DNS 管理 ====================

// ListDNSServices 获取 DNS 服务列表
func (s *Service) ListDNSServices(ctx context.Context) ([]types.DNSServiceInfo, error) {
	var result struct {
		Data []types.DNSServiceInfo `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/dns/services", "GET", nil, &result)
	return result.Data, err
}

// CreateDNSService 创建 DNS 服务
func (s *Service) CreateDNSService(ctx context.Context, service types.CreateDNSServiceRequest) (types.DNSServiceResponse, error) {
	var result types.DNSServiceResponse
	err := s.caller.Call(ctx, "/api/v1/dns/services", "POST", service, &result)
	return result, err
}

// GetDNSService 获取特定 DNS 服务
func (s *Service) GetDNSService(ctx context.Context, serviceID string) (types.DNSServiceResponse, error) {
	var result types.DNSServiceResponse
	err := s.caller.Call(ctx, "/api/v1/dns/services/"+serviceID, "GET", nil, &result)
	return result, err
}

// UpdateDNSService 更新 DNS 服务
func (s *Service) UpdateDNSService(ctx context.Context, serviceID string, service types.CreateDNSServiceRequest) (types.DNSServiceResponse, error) {
	var result types.DNSServiceResponse
	err := s.caller.Call(ctx, "/api/v1/dns/services/"+serviceID, "PUT", service, &result)
	return result, err
}

// DeleteDNSService 删除 DNS 服务
func (s *Service) DeleteDNSService(ctx context.Context, serviceID string) error {
	return s.caller.Call(ctx, "/api/v1/dns/services/"+serviceID, "DELETE", nil, nil)
}
