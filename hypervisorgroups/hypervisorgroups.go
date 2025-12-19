package hypervisorgroups

import (
	"context"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

// ==================== 虚拟化程序组管理 ====================

// ListHypervisorGroups 获取虚拟化程序组列表
func (s *Service) ListHypervisorGroups(ctx context.Context) ([]types.HypervisorGroupInfo, error) {
	var result struct {
		Data []types.HypervisorGroupInfo `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/compute/hypervisors/groups", "GET", nil, &result)
	return result.Data, err
}

// CreateHypervisorGroup 创建虚拟化程序组
func (s *Service) CreateHypervisorGroup(ctx context.Context, group types.CreateHypervisorGroupRequest) (types.HypervisorGroupInfo, error) {
	var result types.HypervisorGroupResponse
	err := s.caller.Call(ctx, "/api/v1/compute/hypervisors/groups", "POST", group, &result)
	return result.Data, err
}

// GetHypervisorGroup 获取特定虚拟化程序组
func (s *Service) GetHypervisorGroup(ctx context.Context, groupID string) (types.HypervisorGroupInfo, error) {
	var result types.HypervisorGroupResponse
	err := s.caller.Call(ctx, "/api/v1/compute/hypervisors/groups/"+groupID, "GET", nil, &result)
	return result.Data, err
}

// UpdateHypervisorGroup 更新虚拟化程序组
func (s *Service) UpdateHypervisorGroup(ctx context.Context, groupID string, group types.CreateHypervisorGroupRequest) (types.HypervisorGroupInfo, error) {
	var result types.HypervisorGroupResponse
	err := s.caller.Call(ctx, "/api/v1/compute/hypervisors/groups/"+groupID, "PUT", group, &result)
	return result.Data, err
}

// DeleteHypervisorGroup 删除虚拟化程序组
func (s *Service) DeleteHypervisorGroup(ctx context.Context, groupID string) error {
	return s.caller.Call(ctx, "/api/v1/compute/hypervisors/groups/"+groupID, "DELETE", nil, nil)
}

// GetHypervisorGroupResources 获取虚拟化程序组资源
func (s *Service) GetHypervisorGroupResources(ctx context.Context, groupID string) (types.HypervisorGroupResourceInfo, error) {
	var result types.HypervisorGroupResourceInfo
	err := s.caller.Call(ctx, "/api/v1/compute/hypervisors/groups/"+groupID+"/resources", "GET", nil, &result)
	return result, err
}
