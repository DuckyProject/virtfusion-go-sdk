package queue

import (
	"context"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

// ==================== 队列和任务管理 ====================

// GetQueueItem 获取队列项
func (s *Service) GetQueueItem(ctx context.Context, queueID string) (types.QueueInfo, error) {
	var result struct {
		Data types.QueueInfo `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/queue/"+queueID, "GET", nil, &result)
	return result.Data, err
}
