package packages

import (
	"context"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

// ==================== 包管理 ====================

// ListPackages 获取包列表
func (s *Service) ListPackages(ctx context.Context) ([]types.PackageInfo, error) {
	var result struct {
		Data []types.PackageInfo `json:"data"`
	}
	err := s.caller.Call(ctx, "/api/v1/packages", "GET", nil, &result)
	return result.Data, err
}

// CreatePackage 创建包
func (s *Service) CreatePackage(ctx context.Context, pkg types.CreatePackageRequest) (types.PackageInfo, error) {
	var result types.PackageResponse
	err := s.caller.Call(ctx, "/api/v1/packages", "POST", pkg, &result)
	return result.Data, err
}

// GetPackage 获取特定包
func (s *Service) GetPackage(ctx context.Context, packageID string) (types.PackageInfo, error) {
	var result types.PackageResponse
	err := s.caller.Call(ctx, "/api/v1/packages/"+packageID, "GET", nil, &result)
	return result.Data, err
}

// UpdatePackage 更新包
func (s *Service) UpdatePackage(ctx context.Context, packageID string, pkg types.CreatePackageRequest) (types.PackageInfo, error) {
	var result types.PackageResponse
	err := s.caller.Call(ctx, "/api/v1/packages/"+packageID, "PUT", pkg, &result)
	return result.Data, err
}

// DeletePackage 删除包
func (s *Service) DeletePackage(ctx context.Context, packageID string) error {
	return s.caller.Call(ctx, "/api/v1/packages/"+packageID, "DELETE", nil, nil)
}
