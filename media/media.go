package media

import (
	"context"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

// ==================== 媒体管理 ====================

// ListISOs 获取 ISO 列表
func (s *Service) ListISOs(ctx context.Context) ([]types.ISOInfo, error) {
	var result struct {
		Data []types.ISOInfo `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/media/iso", "GET", nil, &result)
	return result.Data, err
}

// CreateISO 创建 ISO
func (s *Service) CreateISO(ctx context.Context, iso types.CreateISORequest) (types.ISOResponse, error) {
	var result types.ISOResponse
	err := s.caller.Call(ctx, "/api/v1/media/iso", "POST", iso, &result)
	return result, err
}

// GetISO 获取特定 ISO 信息
func (s *Service) GetISO(ctx context.Context, isoID string) (types.ISOResponse, error) {
	var result types.ISOResponse
	err := s.caller.Call(ctx, "/api/v1/media/iso/"+isoID, "GET", nil, &result)
	return result, err
}

// UpdateISO 更新 ISO
func (s *Service) UpdateISO(ctx context.Context, isoID string, iso types.CreateISORequest) (types.ISOResponse, error) {
	var result types.ISOResponse
	err := s.caller.Call(ctx, "/api/v1/media/iso/"+isoID, "PUT", iso, &result)
	return result, err
}

// DeleteISO 删除 ISO
func (s *Service) DeleteISO(ctx context.Context, isoID string) error {
	return s.caller.Call(ctx, "/api/v1/media/iso/"+isoID, "DELETE", nil, nil)
}

// ListTemplates 获取模板列表
func (s *Service) ListTemplates(ctx context.Context) ([]types.TemplateInfo, error) {
	var result struct {
		Data []types.TemplateInfo `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/media/templates", "GET", nil, &result)
	return result.Data, err
}

// ListTemplatesByServerPackageSpec 从服务器包规格获取模板
func (s *Service) ListTemplatesByServerPackageSpec(ctx context.Context, serverPackageID string) ([]types.TemplateInfo, error) {
	var result struct {
		Data []types.TemplateInfo `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/media/templates/fromServerPackageSpec/"+serverPackageID, "GET", nil, &result)
	return result.Data, err
}
