package selfservice

import "github.com/DuckyProject/virtfusion-go-sdk/types"

import "context"

// ==================== 自助服务 - 信用管理 ====================

// GetSelfServiceCreditByUserExtRelation 通过用户外部关系 ID 获取自助服务信用
func (s *Service) GetSelfServiceCreditByUserExtRelation(ctx context.Context, extRelationID string) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/credit/byUserExtRelationId/"+extRelationID, "GET", nil, &result)
	return result, err
}

// GetSelfServiceCredit 获取自助服务信用
func (s *Service) GetSelfServiceCredit(ctx context.Context, creditID string) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/credit/"+creditID, "GET", nil, &result)
	return result, err
}

// UpdateSelfServiceCredit 更新自助服务信用
func (s *Service) UpdateSelfServiceCredit(ctx context.Context, creditID string, credit any) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/credit/"+creditID, "PUT", credit, &result)
	return result, err
}

// DeleteSelfServiceCredit 删除自助服务信用
func (s *Service) DeleteSelfServiceCredit(ctx context.Context, creditID string) error {
	return s.caller.Call(ctx, "/selfService/credit/"+creditID, "DELETE", nil, nil)
}

// ==================== 自助服务 - 小时组配置文件 ====================

// GetSelfServiceHourlyGroupProfileByUserExtRelation 通过用户外部关系 ID 获取小时组配置文件
func (s *Service) GetSelfServiceHourlyGroupProfileByUserExtRelation(ctx context.Context, extRelationID string) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/hourlyGroupProfile/byUserExtRelationId/"+extRelationID, "GET", nil, &result)
	return result, err
}

// CreateSelfServiceHourlyGroupProfileByUserExtRelation 为用户创建小时组配置文件
func (s *Service) CreateSelfServiceHourlyGroupProfileByUserExtRelation(ctx context.Context, extRelationID string, profile any) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/hourlyGroupProfile/byUserExtRelationId/"+extRelationID, "POST", profile, &result)
	return result, err
}

// UpdateSelfServiceHourlyGroupProfileByUserExtRelation 更新用户的小时组配置文件
func (s *Service) UpdateSelfServiceHourlyGroupProfileByUserExtRelation(ctx context.Context, profileID string, extRelationID string, profile any) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/hourlyGroupProfile/"+profileID+"/byUserExtRelationId/"+extRelationID, "PUT", profile, &result)
	return result, err
}

// DeleteSelfServiceHourlyGroupProfileByUserExtRelation 删除用户的小时组配置文件
func (s *Service) DeleteSelfServiceHourlyGroupProfileByUserExtRelation(ctx context.Context, profileID string, extRelationID string) error {
	return s.caller.Call(ctx, "/selfService/hourlyGroupProfile/"+profileID+"/byUserExtRelationId/"+extRelationID, "DELETE", nil, nil)
}

// ==================== 自助服务 - 资源组配置文件 ====================

// GetSelfServiceResourceGroupProfileByUserExtRelation 通过用户外部关系 ID 获取资源组配置文件
func (s *Service) GetSelfServiceResourceGroupProfileByUserExtRelation(ctx context.Context, extRelationID string) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/resourceGroupProfile/byUserExtRelationId/"+extRelationID, "GET", nil, &result)
	return result, err
}

// CreateSelfServiceResourceGroupProfileByUserExtRelation 为用户创建资源组配置文件
func (s *Service) CreateSelfServiceResourceGroupProfileByUserExtRelation(ctx context.Context, extRelationID string, profile any) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/resourceGroupProfile/byUserExtRelationId/"+extRelationID, "POST", profile, &result)
	return result, err
}

// UpdateSelfServiceResourceGroupProfileByUserExtRelation 更新用户的资源组配置文件
func (s *Service) UpdateSelfServiceResourceGroupProfileByUserExtRelation(ctx context.Context, profileID string, extRelationID string, profile any) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/resourceGroupProfile/"+profileID+"/byUserExtRelationId/"+extRelationID, "PUT", profile, &result)
	return result, err
}

// DeleteSelfServiceResourceGroupProfileByUserExtRelation 删除用户的资源组配置文件
func (s *Service) DeleteSelfServiceResourceGroupProfileByUserExtRelation(ctx context.Context, profileID string, extRelationID string) error {
	return s.caller.Call(ctx, "/selfService/resourceGroupProfile/"+profileID+"/byUserExtRelationId/"+extRelationID, "DELETE", nil, nil)
}

// ==================== 自助服务 - 资源包 ====================

// GetSelfServiceResourcePackByUserExtRelation 通过用户外部关系 ID 获取资源包
func (s *Service) GetSelfServiceResourcePackByUserExtRelation(ctx context.Context, extRelationID string) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/resourcePack/byUserExtRelationId/"+extRelationID, "GET", nil, &result)
	return result, err
}

// CreateSelfServiceResourcePackByUserExtRelation 为用户创建资源包
func (s *Service) CreateSelfServiceResourcePackByUserExtRelation(ctx context.Context, extRelationID string, pack any) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/resourcePack/byUserExtRelationId/"+extRelationID, "POST", pack, &result)
	return result, err
}

// GetSelfServiceResourcePack 获取自助服务资源包
func (s *Service) GetSelfServiceResourcePack(ctx context.Context, packID string) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/resourcePack/"+packID, "GET", nil, &result)
	return result, err
}

// UpdateSelfServiceResourcePack 更新自助服务资源包
func (s *Service) UpdateSelfServiceResourcePack(ctx context.Context, packID string, pack any) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/resourcePack/"+packID, "PUT", pack, &result)
	return result, err
}

// DeleteSelfServiceResourcePack 删除自助服务资源包
func (s *Service) DeleteSelfServiceResourcePack(ctx context.Context, packID string) error {
	return s.caller.Call(ctx, "/selfService/resourcePack/"+packID, "DELETE", nil, nil)
}

// ==================== 自助服务 - 小时统计 ====================

// GetSelfServiceHourlyStatsByUserExtRelation 通过用户外部关系 ID 获取小时统计
func (s *Service) GetSelfServiceHourlyStatsByUserExtRelation(ctx context.Context, extRelationID string) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/hourlyStats/byUserExtRelationId/"+extRelationID, "GET", nil, &result)
	return result, err
}

// ==================== 自助服务 - 访问控制 ====================

// GetSelfServiceAccessByUserExtRelation 通过用户外部关系 ID 获取访问控制
func (s *Service) GetSelfServiceAccessByUserExtRelation(ctx context.Context, extRelationID string) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/access/byUserExtRelationId/"+extRelationID, "GET", nil, &result)
	return result, err
}

// UpdateSelfServiceAccessByUserExtRelation 更新用户的访问控制
func (s *Service) UpdateSelfServiceAccessByUserExtRelation(ctx context.Context, extRelationID string, access any) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/access/byUserExtRelationId/"+extRelationID, "PUT", access, &result)
	return result, err
}

// ==================== 自助服务 - 报告 ====================

// GetSelfServiceReportByUserExtRelation 通过用户外部关系 ID 获取报告
func (s *Service) GetSelfServiceReportByUserExtRelation(ctx context.Context, extRelationID string) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/report/byUserExtRelationId/"+extRelationID, "GET", nil, &result)
	return result, err
}

// ==================== 自助服务 - 小时资源包 ====================

// GetSelfServiceHourlyResourcePackByUserExtRelation 通过用户外部关系 ID 获取小时资源包
func (s *Service) GetSelfServiceHourlyResourcePackByUserExtRelation(ctx context.Context, extRelationID string) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/hourlyResourcePack/byUserExtRelationId/"+extRelationID, "GET", nil, &result)
	return result, err
}

// CreateSelfServiceHourlyResourcePackByUserExtRelation 为用户创建小时资源包
func (s *Service) CreateSelfServiceHourlyResourcePackByUserExtRelation(ctx context.Context, extRelationID string, pack any) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/hourlyResourcePack/byUserExtRelationId/"+extRelationID, "POST", pack, &result)
	return result, err
}

// ==================== 自助服务 - 使用情况 ====================

// GetSelfServiceUsageByUserExtRelation 通过用户外部关系 ID 获取使用情况
func (s *Service) GetSelfServiceUsageByUserExtRelation(ctx context.Context, extRelationID string) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/usage/byUserExtRelationId/"+extRelationID, "GET", nil, &result)
	return result, err
}

// ==================== 自助服务 - 资源包服务器 ====================

// GetSelfServiceResourcePackServers 获取资源包服务器
func (s *Service) GetSelfServiceResourcePackServers(ctx context.Context, packID string) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/resourcePackServers/"+packID, "GET", nil, &result)
	return result, err
}

// UpdateSelfServiceResourcePackServers 更新资源包服务器
func (s *Service) UpdateSelfServiceResourcePackServers(ctx context.Context, packID string, servers any) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/resourcePackServers/"+packID, "PUT", servers, &result)
	return result, err
}

// SuspendSelfServiceResourcePackServers 暂停资源包服务器
func (s *Service) SuspendSelfServiceResourcePackServers(ctx context.Context, packID string) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/resourcePackServers/"+packID+"/suspend", "POST", nil, &result)
	return result, err
}

// UnsuspendSelfServiceResourcePackServers 恢复资源包服务器
func (s *Service) UnsuspendSelfServiceResourcePackServers(ctx context.Context, packID string) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/resourcePackServers/"+packID+"/unsuspend", "POST", nil, &result)
	return result, err
}

// ==================== 自助服务 - 货币 ====================

// GetSelfServiceCurrencies 获取自助服务货币
func (s *Service) GetSelfServiceCurrencies(ctx context.Context) (types.CurrenciesResponse, error) {
	var result types.CurrenciesResponse
	err := s.caller.Call(ctx, "/selfService/currencies", "GET", nil, &result)
	return result, err
}

// GetCurrencies 获取货币列表 (别名)
func (s *Service) GetCurrencies(ctx context.Context) (types.CurrenciesResponse, error) {
	return s.GetSelfServiceCurrencies(ctx)
}

// CreateSelfServiceCurrency 创建自助服务货币
func (s *Service) CreateSelfServiceCurrency(ctx context.Context, currency any) (any, error) {
	var result any
	err := s.caller.Call(ctx, "/selfService/currencies", "POST", currency, &result)
	return result, err
}
