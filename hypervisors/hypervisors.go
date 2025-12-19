package hypervisors

import (
	"context"
	"strconv"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

// ==================== 虚拟化程序管理 ====================

// ListHypervisors 获取虚拟化程序列表
func (s *Service) ListHypervisors(ctx context.Context) ([]types.HypervisorInfo, error) {
	var result struct {
		Data []types.HypervisorInfo `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/compute/hypervisors", "GET", nil, &result)
	return result.Data, err
}

// CreateHypervisor 创建虚拟化程序
func (s *Service) CreateHypervisor(ctx context.Context, hypervisor types.CreateHypervisorRequest) (types.HypervisorInfo, error) {
	var result types.HypervisorResponse
	err := s.caller.Call(ctx, "/api/v1/compute/hypervisors", "POST", hypervisor, &result)
	return result.Data, err
}

// GetHypervisor 获取特定虚拟化程序
func (s *Service) GetHypervisor(ctx context.Context, hypervisorID string) (types.HypervisorInfo, error) {
	var result types.HypervisorResponse
	err := s.caller.Call(ctx, "/api/v1/compute/hypervisors/"+hypervisorID, "GET", nil, &result)
	return result.Data, err
}

// UpdateHypervisor 更新虚拟化程序
func (s *Service) UpdateHypervisor(ctx context.Context, hypervisorID string, hypervisor types.CreateHypervisorRequest) (types.HypervisorInfo, error) {
	var result types.HypervisorResponse
	err := s.caller.Call(ctx, "/api/v1/compute/hypervisors/"+hypervisorID, "PUT", hypervisor, &result)
	return result.Data, err
}

// DeleteHypervisor 删除虚拟化程序
func (s *Service) DeleteHypervisor(ctx context.Context, hypervisorID string) error {
	return s.caller.Call(ctx, "/api/v1/compute/hypervisors/"+hypervisorID, "DELETE", nil, nil)
}

// GetHypervisorsInfo 获取虚拟化程序详细信息
func (s *Service) GetHypervisorsInfo(ctx context.Context) (types.HypervisorData, error) {
	var info types.HypervisorsInfo
	err := s.caller.Call(ctx, "/api/v1/compute/hypervisors/"+strconv.Itoa(s.hypervisorID), "GET", nil, &info)
	return info.Data, err
}

// GetHypervisorsInfoRaw 获取虚拟化程序详细信息（原始包装格式）
func (s *Service) GetHypervisorsInfoRaw(ctx context.Context) (types.HypervisorsInfo, error) {
	var info types.HypervisorsInfo
	err := s.caller.Call(ctx, "/api/v1/compute/hypervisors/"+strconv.Itoa(s.hypervisorID), "GET", nil, &info)
	return info, err
}
