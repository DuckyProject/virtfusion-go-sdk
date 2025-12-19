package types

// Stats 来自 VirtFusion 的 stats API。
type Stats struct {
	CPUSeries       []CPUSeries     `json:"cpu_series"`
	DatabaseSummary DatabaseSummary `json:"database_summary"`
	DiskSeries      DiskSeries      `json:"disk_series"`
	MemorySeries    []MemorySeries  `json:"memory_series"`
	NetworkDaily    NetworkDaily    `json:"network_daily"`
	NetworkSeries   NetworkSeries   `json:"network_series"`
}

type CPUSeries struct {
	Count     int    `json:"count"`
	System    uint64 `json:"system"`
	Time      uint64 `json:"time"`
	Timestamp int64  `json:"timestamp"`
	User      uint64 `json:"user"`
}

type Instances struct {
	CPUSeries     []string `json:"cpu_series"`
	DiskSeries    []string `json:"disk_series"`
	MemorySeries  []string `json:"memory_series"`
	NetworkDaily  []string `json:"network_daily"`
	NetworkSeries []string `json:"network_series"`
}

type TypeCount struct {
	CPUSeries     int `json:"cpu_series"`
	DiskSeries    int `json:"disk_series"`
	MemorySeries  int `json:"memory_series"`
	NetworkDaily  int `json:"network_daily"`
	NetworkSeries int `json:"network_series"`
}

type DatabaseSummary struct {
	Instances      Instances `json:"instances"`
	TotalDatabases int       `json:"total_databases"`
	TypeCount      TypeCount `json:"type_count"`
	UUIDDirectory  string    `json:"uuid_directory"`
}

type Disk struct {
	ReadBytes  int `json:"read_bytes"`
	ReadReqs   int `json:"read_reqs"`
	Timestamp  int `json:"timestamp"`
	WriteBytes int `json:"write_bytes"`
	WriteReqs  int `json:"write_reqs"`
}

type DiskSeries map[string][]Disk

type MemorySeries struct {
	Actual     int `json:"actual"`      // 实际内存
	Available  int `json:"available"`   // 可用内存
	DiskCaches int `json:"disk_caches"` // 磁盘缓存
	Res1       int `json:"res_1"`       // 保留 1
	Res2       int `json:"res_2"`       // 保留 2
	Res3       int `json:"res_3"`       // 保留 3
	Timestamp  int `json:"timestamp"`   // 时间戳
	Unused     int `json:"unused"`      // 未使用内存
	Usable     int `json:"usable"`      // 可用内存
}

type InterfaceDayly struct {
	FilteredTotal int `json:"filtered_total"`
	RxTotal       int `json:"rx_total"`
	Timestamp     int `json:"timestamp"`
	Total         int `json:"total"`
	TxTotal       int `json:"tx_total"`
}

type NetworkDaily map[string][]InterfaceDayly

type InterfaceSeries struct {
	Rx        int `json:"rx"`
	Timestamp int `json:"timestamp"`
	Total     int `json:"total"`
	Tx        int `json:"tx"`
}

type NetworkSeries map[string][]InterfaceSeries
