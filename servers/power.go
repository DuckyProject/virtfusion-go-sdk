package servers

import (
	"context"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

// ==================== 服务器电源管理 ====================

// StartServer 启动服务器
func (s *Service) StartServer(ctx context.Context, serverID string) (types.ServerPowerResponse, error) {
	var result types.ServerPowerResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/power/boot", "POST", nil, &result)
	return result, err
}

// StopServer 停止服务器
func (s *Service) StopServer(ctx context.Context, serverID string) (types.ServerPowerResponse, error) {
	var result types.ServerPowerResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/power/shutdown", "POST", nil, &result)
	return result, err
}

// RestartServer 重启服务器
func (s *Service) RestartServer(ctx context.Context, serverID string) (types.ServerRestartResponse, error) {
	var result types.ServerRestartResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/power/restart", "POST", nil, &result)
	return result, err
}

// PowerOffServer 强制关闭服务器
func (s *Service) PowerOffServer(ctx context.Context, serverID string) (types.ServerPowerResponse, error) {
	var result types.ServerPowerResponse
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/power/poweroff", "POST", nil, &result)
	return result, err
}
