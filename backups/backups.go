package backups

import (
	"context"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

// ==================== 备份管理 ====================

// ListServerBackups 获取服务器备份
func (s *Service) ListServerBackups(ctx context.Context, serverID string) ([]types.ServerBackupInfo, error) {
	var result struct {
		Data []types.ServerBackupInfo `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/backups/server/"+serverID, "GET", nil, &result)
	return result.Data, err
}
