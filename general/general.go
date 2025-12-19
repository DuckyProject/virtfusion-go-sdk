package general

import (
	"context"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

// ==================== 通用连接和测试 ====================

// Ping 连接到 VirtFusion (测试连接)
func (s *Service) Ping(ctx context.Context) (types.ConnectResponse, error) {
	var result types.ConnectResponse
	err := s.caller.Call(ctx, "/connect", "GET", nil, &result)
	return result, err
}

// Ping 为唯一连接测试入口（不提供别名/兼容层）。
