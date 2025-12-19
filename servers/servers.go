package servers

import (
	"context"
	"fmt"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

// ==================== 服务器核心管理 ====================

// CreateServer 创建服务器
func (s *Service) CreateServer(ctx context.Context, createInfo types.CreateServerRequest) (types.Server, error) {
	createInfo.HypervisorID = s.hypervisorID
	var info types.ServerResponse
	err := s.caller.Call(ctx, "/api/v1/servers", "POST", createInfo, &info)
	if err != nil {
		return types.Server{}, err
	}
	return info.Data, err
}

// GetServer 获取服务器信息
func (s *Service) GetServer(ctx context.Context, serverID string) (types.Server, error) {
	var info types.ServerResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"?remoteState=true", "GET", nil, &info)
	remoteState, err := info.Data.GetRemoteState()
	if err == nil {
		info.Data.RemoteState = *remoteState
	}
	return info.Data, err
}

// DeleteServer 删除服务器
func (s *Service) DeleteServer(ctx context.Context, serverID string) error {
	return s.caller.Call(ctx, "/api/v1/servers/"+serverID+"?delay=0", "DELETE", nil, nil)
}

// RebuildServer 重建服务器
// 参数:
//   - serverID: 服务器 ID
//   - req: 重建服务器配置参数
//
// 返回:
//   - Server: 重建后的服务器信息
//   - error: 错误信息，如果操作成功则为 nil
func (s *Service) RebuildServer(ctx context.Context, serverID string, req types.RebuildServerRequest) (types.Server, error) {
	buildData := map[string]any{
		"operatingSystemId": req.OperatingSystemID,
		"name":              req.Name,
		"hostname":          req.Hostname,
		"sshKeys":           req.SSHKeys,
		"vnc":               req.VNC,
		"ipv6":              req.IPv6,
		"swap":              req.Swap,
		"email":             req.Email,
	}
	var result types.ServerResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/build", "POST", buildData, &result)
	return result.Data, err
}

// UpdateServer 更新服务器
func (s *Service) UpdateServer(ctx context.Context, serverID string, updateData types.UpdateServerRequest) (types.Server, error) {
	var result types.ServerResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID, "POST", updateData, &result)
	return result.Data, err
}

// UpdateServerPlan 更新服务器计划/更改服务器包
func (s *Service) UpdateServerPlan(ctx context.Context, serverID string, planID int) (types.UpdateServerPlanResponse, error) {
	packageIDStr := fmt.Sprintf("%d", planID)
	updateData := map[string]any{
		"backupPlan":                  true,
		"cpu":                         true,
		"memory":                      true,
		"primaryDiskSize":             true,
		"primaryNetworkInboundSpeed":  true,
		"primaryNetworkOutboundSpeed": true,
		"primaryNetworkTraffic":       true,
		"primaryDiskReadIOPS":         true,
		"primaryDiskWriteIOPS":        true,
		"primaryDiskReadThroughput":   true,
		"primaryDiskWriteThroughput":  true,
	}
	var result types.UpdateServerPlanResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/package/"+packageIDStr, "PUT", updateData, &result)
	return result, err
}

// GetServerStatus 获取服务器状态信息
func (s *Service) GetServerStatus(ctx context.Context, serverID string) (int, error) {
	serverInfo, err := s.GetServer(ctx, serverID)
	if err != nil {
		return -1, err
	}
	return getStatusFromState(serverInfo.RemoteState.State), nil
}

// ToggleVNC 启用或禁用服务器 VNC 目前只发现了开启 vnc 和获取 vnc 信息的功能 关闭 vnc 似乎无效
// 参数:
//   - serverID: 服务器 ID
//
// 返回:
//   - VNCResponse: VNC 配置信息，包含 IP、端口、密码等
//   - error: 错误信息，如果操作成功则为 nil
func (s *Service) ToggleVNC(ctx context.Context, serverID string) (types.VNCResponse, error) {
	var result types.VNCResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/vnc", "POST", nil, &result)
	return result, err
}

func (s *Service) ResetServerPassword(ctx context.Context, serverID string) (newPassword string, queueID int, err error) {
	// {
	// "data": {
	//     "queueId": 25,
	//     "expectedPassword": "wof22herxSbRGXMGrBea"
	// }}
	var result struct {
		Data struct {
			QueueID          int    `json:"queueId"`
			ExpectedPassword string `json:"expectedPassword"`
		} `json:"data"`
	}
	err = s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/resetPassword", "POST", map[string]any{
		"user":     "root",
		"sendMail": false,
	}, &result)
	return result.Data.ExpectedPassword, result.Data.QueueID, err
}

// SuspendServer 挂起服务器
func (s *Service) SuspendServer(ctx context.Context, serverID string, reason string) error {
	data := types.SuspendServerRequest{Reason: reason}
	return s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/suspend", "POST", data, nil)
}

// UnsuspendServer 取消挂起服务器
func (s *Service) UnsuspendServer(ctx context.Context, serverID string) error {
	return s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/unsuspend", "POST", nil, nil)
}

// UpdateServerName 更新服务器名称
func (s *Service) UpdateServerName(ctx context.Context, serverID string, name, hostname string) (types.Server, error) {
	data := types.UpdateServerNameRequest{
		Name:     name,
		Hostname: hostname,
	}
	var result types.ServerResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/modify/name", "PUT", data, &result)
	return result.Data, err
}

// UpdateServerTraffic 更新服务器流量限制
func (s *Service) UpdateServerTraffic(ctx context.Context, serverID string, traffic int) (types.Server, error) {
	data := types.UpdateServerTrafficRequest{Traffic: traffic}
	var result types.ServerResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/modify/traffic", "PUT", data, &result)
	return result.Data, err
}

// UpdateServerCPUThrottle 更新服务器 CPU 限制
func (s *Service) UpdateServerCPUThrottle(ctx context.Context, serverID string, cpuThrottle int) (types.Server, error) {
	data := types.UpdateServerCPUThrottleRequest{CPUThrottle: cpuThrottle}
	var result types.ServerResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/modify/cpuThrottle", "PUT", data, &result)
	return result.Data, err
}

// UpdateServerOwner 更新服务器所有权
func (s *Service) UpdateServerOwner(ctx context.Context, serverID string, newOwnerID string) (types.Server, error) {
	data := types.UpdateServerOwnerRequest{NewOwnerID: newOwnerID}
	var result types.ServerResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/owner/"+newOwnerID, "PUT", data, &result)
	return result.Data, err
}

// ListServersByUser 获取用户的服务器列表
func (s *Service) ListServersByUser(ctx context.Context, userID string) ([]types.Server, error) {
	var result struct {
		Data []types.Server `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/servers/user/"+userID, "GET", nil, &result)
	return result.Data, err
}

// ListServerTemplates 获取服务器模板
func (s *Service) ListServerTemplates(ctx context.Context, serverID string) ([]types.ServerTemplateInfo, error) {
	var result struct {
		Data []types.ServerTemplateInfo `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/templates", "GET", nil, &result)
	return result.Data, err
}

// GetServerTraffic 获取服务器流量信息
func (s *Service) GetServerTraffic(ctx context.Context, serverID string) (types.ServerTrafficInfo, error) {
	var result types.ServerTrafficInfo
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/traffic", "GET", nil, &result)
	return result, err
}

// UpdateServerBackupPlan 更新服务器备份计划
func (s *Service) UpdateServerBackupPlan(ctx context.Context, serverID string, planID int) (types.UpdateServerBackupPlanResponse, error) {
	data := types.BackupPlanRequest{PlanID: planID}
	var result types.UpdateServerBackupPlanResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/backups/plan/"+fmt.Sprintf("%d", planID), "POST", data, &result)
	return result, err
}

// DeleteServerBackupPlan 删除服务器备份计划
func (s *Service) DeleteServerBackupPlan(ctx context.Context, serverID string, planID int) error {
	return s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/backups/plan/"+fmt.Sprintf("%d", planID), "DELETE", nil, nil)
}

// getStatusFromState 将 VirtFusion 状态转换为兼容的数字状态
func getStatusFromState(state string) int {
	switch state {
	case "complete", "running":
		return 1 // 运行中
	case "stopped", "shutdown":
		return 0 // 停止
	case "queued", "building":
		return 2 // 构建中
	case "paused":
		return 3 // 暂停(封禁)
	default:
		return -1 // 未知状态
	}
}
