package types

// CreateServerRequest 为对外统一命名的创建服务器请求。
// 当前与历史结构体 CreateInfo 等价。
type CreateServerRequest = CreateInfo

// UpdateServerRequest 为对外统一命名的更新服务器请求。
// 当前与历史结构体 ServerUpdateRequest 等价。
type UpdateServerRequest = ServerUpdateRequest

// RebuildServerRequest 为对外统一命名的重建服务器请求（不包含 serverID，serverID 通过方法参数传入）。
type RebuildServerRequest struct {
	OperatingSystemID int    `json:"operatingSystemId"` // 操作系统 ID
	Name              string `json:"name"`              // 服务器名称
	Hostname          string `json:"hostname"`          // 主机名
	SSHKeys           []int  `json:"sshKeys"`           // SSH 密钥列表
	VNC               bool   `json:"vnc"`               // 是否启用 VNC
	IPv6              bool   `json:"ipv6"`              // 是否启用 IPv6
	Swap              int    `json:"swap"`              // 交换空间大小(MB)
	Email             bool   `json:"email"`             // 是否发送邮件通知
}
