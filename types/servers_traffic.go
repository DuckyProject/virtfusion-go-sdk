package types

// AddTrafficBlockRequest 添加流量块请求结构体
type AddTrafficBlockRequest struct {
	Month  int `json:"month"`  // 月份数值
	Amount int `json:"amount"` // 流量大小 (GB)
}

// TrafficBlockInfo 已分配的流量块信息
type TrafficBlockInfo struct {
	ID      int    `json:"id"`      // 流量块 ID
	Current bool   `json:"current"` // 是否为当前月份
	Month   int    `json:"month"`   // 月份
	Traffic int    `json:"traffic"` // 流量大小(GB)
	Start   string `json:"start"`   // 开始时间
	End     string `json:"end"`     // 结束时间
	Added   string `json:"added"`   // 添加时间
}

// MonthInfo 月份信息
type MonthInfo struct {
	Month int    `json:"month"` // 月份
	Start string `json:"start"` // 开始时间
	End   string `json:"end"`   // 结束时间
}

// AvailableTraffic 可用流量信息
type AvailableTraffic struct {
	Total   int                  `json:"total"`   // 总月数
	Current MonthInfo            `json:"current"` // 当前月信息
	Months  map[string]MonthInfo `json:"months"`  // 所有月份信息
}

// TrafficStatsData 流量统计数据
type TrafficStatsData struct {
	Assigned  []TrafficBlockInfo `json:"assigned"`  // 已分配的流量块
	Available AvailableTraffic   `json:"available"` // 可用流量信息
}
