package servers

import (
	"context"
	"strconv"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

// ==================== 服务器流量管理 ====================

// CreateTrafficBlock 添加流量块
func (s *Service) CreateTrafficBlock(ctx context.Context, serverID string, month int, amount int) error {
	request := types.AddTrafficBlockRequest{
		Month:  month,
		Amount: amount,
	}
	return s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/traffic/blocks", "POST", request, nil)
}

// DeleteTrafficBlock 删除流量块
func (s *Service) DeleteTrafficBlock(ctx context.Context, serverID string, blockID int) error {
	return s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/traffic/blocks/"+strconv.Itoa(blockID), "DELETE", nil, nil)
}

// GetTrafficStats 获取服务器流量统计
func (s *Service) GetTrafficStats(ctx context.Context, serverID string) (types.TrafficStatsData, error) {
	var result struct {
		Data types.TrafficStatsData `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/servers/"+serverID+"/traffic", "GET", nil, &result)
	return result.Data, err
}
