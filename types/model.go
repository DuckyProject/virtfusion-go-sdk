package types

import (
	"encoding/json"
	"strconv"
	"time"
)

// ==================== 服务器创建和信息结构体 ====================

// CreateInfo 创建服务器请求结构体
type CreateInfo struct {
	PackageID                  int   `json:"packageId,omitempty"`
	UserID                     int   `json:"userId,omitempty"`
	HypervisorID               int   `json:"hypervisorId,omitempty"`
	IPv4                       int   `json:"ipv4,omitempty"`
	Storage                    int   `json:"storage,omitempty"`
	Traffic                    int   `json:"traffic,omitempty"`
	Memory                     int   `json:"memory,omitempty"`
	CpuCores                   int   `json:"cpuCores,omitempty"`
	NetworkSpeedInbound        int   `json:"networkSpeedInbound,omitempty"`
	NetworkSpeedOutbound       int   `json:"networkSpeedOutbound,omitempty"`
	StorageProfile             int   `json:"storageProfile,omitempty"`
	NetworkProfile             int   `json:"networkProfile,omitempty"`
	FirewallRulesets           []int `json:"firewallRulesets,omitempty"`
	HypervisorAssetGroups      []int `json:"hypervisorAssetGroups,omitempty"`
	AdditionalStorage1Enable   bool  `json:"additionalStorage1Enable,omitempty"`
	AdditionalStorage2Enable   bool  `json:"additionalStorage2Enable,omitempty"`
	AdditionalStorage1Profile  int   `json:"additionalStorage1Profile,omitempty"`
	AdditionalStorage2Profile  int   `json:"additionalStorage2Profile,omitempty"`
	AdditionalStorage1Capacity int   `json:"additionalStorage1Capacity,omitempty"`
	AdditionalStorage2Capacity int   `json:"additionalStorage2Capacity,omitempty"`
}

// ServerResponse 服务器响应结构体（带 Data 包装）
type ServerResponse struct {
	Data Server `json:"data"`
}

// Server 服务器核心数据结构体（直接访问）
type Server struct {
	ID                  int       `json:"id"`
	OwnerID             int       `json:"ownerId"`
	HypervisorID        int       `json:"hypervisorId"`
	Arch                int       `json:"arch"`
	Name                string    `json:"name"`
	SelfService         int       `json:"selfService"`
	SelfServiceSettings []any     `json:"selfServiceSettings"`
	Hostname            any       `json:"hostname"`
	CommissionStatus    int       `json:"commissionStatus"`
	Uuid                string    `json:"uuid"`
	State               string    `json:"state"`
	Migratable          bool      `json:"migratable"`
	Timezone            string    `json:"timezone"`
	MigrateLevel        int       `json:"migrateLevel"`
	DeleteLevel         int       `json:"deleteLevel"`
	ConfigLevel         int       `json:"configLevel"`
	BackupLevel         int       `json:"backupLevel"`
	Elevated            bool      `json:"elevated"`
	Rescue              int       `json:"rescue"` // 新增 rescue 字段
	ElevateID           any       `json:"elevateId"`
	Elevate             bool      `json:"elevate"`
	Destroyable         bool      `json:"destroyable"`
	Rebuild             bool      `json:"rebuild"`
	Suspended           bool      `json:"suspended"`
	Protected           bool      `json:"protected"`
	BuildFailed         bool      `json:"buildFailed"`
	PrimaryNetworkDhcp4 bool      `json:"primaryNetworkDhcp4"`
	PrimaryNetworkDhcp6 bool      `json:"primaryNetworkDhcp6"`
	Built               any       `json:"built"`
	Created             time.Time `json:"created"`
	Updated             time.Time `json:"updated"`
	Traffic             struct {
		Public struct {
			CountMethod   int `json:"countMethod"`
			CurrentPeriod struct {
				Start time.Time `json:"start"`
				End   time.Time `json:"end"`
				Limit int       `json:"limit"`
			} `json:"currentPeriod"`
		} `json:"public"`
	} `json:"traffic"`
	Settings struct {
		OsTemplateInstall   bool     `json:"osTemplateInstall"`
		OsTemplateInstallID int      `json:"osTemplateInstallId"`
		Password            string   `json:"decryptedPassword"`
		BackupPlan          any      `json:"backupPlan"`
		Uefi                bool     `json:"uefi"`
		UefiType            int      `json:"uefiType"`
		CloudInit           bool     `json:"cloudInit"`
		CloudInitType       int      `json:"cloudInitType"`
		Config              any      `json:"config"` // 修改为 any 类型以支持对象结构
		UserConfig          []any    `json:"userConfig"`
		BootOrder           []string `json:"bootOrder"`
		TpmType             int      `json:"tpmType"`
		NetworkBoot         bool     `json:"networkBoot"`
		BootMenu            int      `json:"bootMenu"`
		CustomISO           int      `json:"customISO"`
		SecurityDriver      int      `json:"securityDriver"`
		MemBalloon          struct {
			Model             int `json:"model"`
			AutoDeflate       int `json:"autoDeflate"`
			FreePageReporting int `json:"freePageReporting"`
		} `json:"memBalloon"`
		Hyperv struct {
			Enabled         bool   `json:"enabled"`
			Passthrough     bool   `json:"passthrough"`
			Relaxed         int    `json:"relaxed"`
			Vapic           int    `json:"vapic"`
			Spinlocks       int    `json:"spinlocks"`
			Vpindex         int    `json:"vpindex"`
			Runtime         int    `json:"runtime"`
			Synic           int    `json:"synic"`
			Stimer          int    `json:"stimer"`
			Reset           int    `json:"reset"`
			VendorID        int    `json:"vendorId"`
			Frequencies     int    `json:"frequencies"`
			Reenlightenment int    `json:"reenlightenment"`
			Tlbflush        int    `json:"tlbflush"`
			Ipi             int    `json:"ipi"`
			Evmcs           int    `json:"evmcs"`
			VendorIDValue   string `json:"vendorIDValue"`
			SpinlocksValue  int    `json:"spinlocksValue"`
			ClockEnabled    int    `json:"clockEnabled"`
		} `json:"hyperv"`
		Extended struct {
			CpuFlags struct {
				Topoext string `json:"topoext"`
				Svm     string `json:"svm"`
				Vmx     string `json:"vmx"`
			} `json:"cpuFlags"`
		} `json:"extended"`
		MachineType string `json:"machineType"`
		PciPorts    int    `json:"pciPorts"`
		Resources   struct {
			Memory   int `json:"memory"`
			Storage  int `json:"storage"`
			Traffic  int `json:"traffic"`
			CpuCores int `json:"cpuCores"`
		} `json:"resources"`
	} `json:"settings"`
	Os struct { // 新增 OS 字段
		TemplateID   any `json:"templateId"`
		TemplateName any `json:"templateName"`
	} `json:"os"`
	Cpu struct {
		Cores     int    `json:"cores"`
		Type      string `json:"type"`
		TypeExact string `json:"typeExact"`
		Shares    int    `json:"shares"`
		Throttle  int    `json:"throttle"`
		Topology  struct {
			Enabled bool `json:"enabled"`
			Sockets int  `json:"sockets"`
			Cores   int  `json:"cores"`
			Threads int  `json:"threads"`
			Dies    int  `json:"dies"`
		} `json:"topology"`
	} `json:"cpu"`

	BackupPlan struct {
		ID   any `json:"id"`
		Name any `json:"name"`
	} `json:"backupPlan"`
	Vnc struct {
		Ip      string `json:"ip"`
		Port    int    `json:"port"`
		Enabled bool   `json:"enabled"`
	} `json:"vnc"`
	Network struct {
		Interfaces []struct {
			ID                     int    `json:"id"`
			Order                  int    `json:"order"`
			Enabled                bool   `json:"enabled"`
			Tag                    int64  `json:"tag"`
			Name                   string `json:"name"`
			Type                   string `json:"type"`
			Driver                 any    `json:"driver"`
			ProcessQueues          any    `json:"processQueues"`
			Mac                    string `json:"mac"`
			Ipv4ToMac              any    `json:"ipv4ToMac"`
			Ipv6ToMac              any    `json:"ipv6ToMac"`
			InTrafficCount         bool   `json:"inTrafficCount"`
			OutTrafficCount        bool   `json:"outTrafficCount"`
			InAverage              int    `json:"inAverage"`
			InPeak                 int    `json:"inPeak"`
			InBurst                int    `json:"inBurst"`
			OutAverage             int    `json:"outAverage"`
			OutPeak                int    `json:"outPeak"`
			OutBurst               int    `json:"outBurst"`
			IpFilter               bool   `json:"ipFilter"`
			Vlans                  []any  `json:"vlans"`
			IpFilterType           string `json:"ipFilterType"`
			PortIsolated           bool   `json:"portIsolated"`
			Ipv4Resolver1          int    `json:"ipv4_resolver_1"`
			Ipv4Resolver2          int    `json:"ipv4_resolver_2"`
			Ipv6Resolver1          int    `json:"ipv6_resolver_1"`
			Ipv6Resolver2          int    `json:"ipv6_resolver_2"`
			NetworkProfile         int    `json:"networkProfile"`
			DhcpV4                 int    `json:"dhcpV4"`
			DhcpV6                 int    `json:"dhcpV6"`
			FirewallEnabled        bool   `json:"firewallEnabled"`
			HypervisorNetwork      int    `json:"hypervisorNetwork"`
			IsNat                  bool   `json:"isNat"`
			Nat                    bool   `json:"nat"` // 修复类型：从 struct 改为 bool
			Firewall               []any  `json:"firewall"`
			HypervisorConnectivity struct {
				ID      int    `json:"id"`
				Type    string `json:"type"`
				Bridge  string `json:"bridge"`
				Mtu     any    `json:"mtu"`
				Primary bool   `json:"primary"`
				Default bool   `json:"default"`
			} `json:"hypervisorConnectivity"`
			IpWhitelist []any `json:"ipWhitelist"`
			Actions     []any `json:"actions"`
			Ipv4        []struct {
				ID        int    `json:"id"`
				Order     int    `json:"order"`
				Enabled   bool   `json:"enabled"`
				BlockID   int    `json:"blockId"`
				Address   string `json:"address"`
				Gateway   string `json:"gateway"`
				Netmask   string `json:"netmask"`
				Resolver1 string `json:"resolver1"`
				Resolver2 string `json:"resolver2"`
				Rdns      any    `json:"rdns"`
				Mac       any    `json:"mac"`
			} `json:"ipv4"`
			Ipv6 []any `json:"ipv6"`
		} `json:"interfaces"`
		SecondaryInterfaces []any `json:"secondaryInterfaces"`
	} `json:"network"`
	Storage []struct {
		ID              int      `json:"_id"` // 存储项的内部 ID
		ID1             int      `json:"id"`  // 存储项的公开 ID
		Cache           any      `json:"cache"`
		Bus             any      `json:"bus"`
		Capacity        int      `json:"capacity"`
		Drive           string   `json:"drive"`
		DatastoreDiskID any      `json:"datastoreDiskId"`
		Filesystem      any      `json:"filesystem"`
		Driver          struct { // 新增 driver 字段
			Io int `json:"io"`
		} `json:"driver"`
		Iops struct {
			Read  any `json:"read"`
			Write any `json:"write"`
		} `json:"iops"`
		Bytes struct {
			Read  any `json:"read"`
			Write any `json:"write"`
		} `json:"bytes"`
		Type                string    `json:"type"`
		Profile             int       `json:"profile"`
		Status              int       `json:"status"`
		Enabled             bool      `json:"enabled"`
		Primary             bool      `json:"primary"`
		Created             time.Time `json:"created"`
		Updated             time.Time `json:"updated"`
		Datastore           []any     `json:"datastore"`
		Name                string    `json:"name"`
		Filename            string    `json:"filename"`
		HypervisorStorageID any       `json:"hypervisorStorageId"`
		Local               bool      `json:"local"`
		LocationType        string    `json:"locationType"`
		Path                string    `json:"path"`
	} `json:"storage"`
	Hypervisor struct {
		ID          int    `json:"id"`
		Ip          string `json:"ip"`
		Hostname    any    `json:"hostname"`
		Port        int    `json:"port"`
		Maintenance bool   `json:"maintenance"`
		GroupID     int    `json:"groupId"`
		Group       struct {
			Name string `json:"name"`
			Icon any    `json:"icon"`
		} `json:"group"`
		Timezone             string    `json:"timezone"`
		ForceIPv6            bool      `json:"forceIPv6"`
		VncListenType        int       `json:"vncListenType"`
		DisplayName          any       `json:"displayName"`
		NfType               int       `json:"nfType"`
		BackupStorageType    int       `json:"backupStorageType"`
		DefaultDiskType      string    `json:"defaultDiskType"`
		DefaultDiskCacheType string    `json:"defaultDiskCacheType"`
		DefaultCPU           string    `json:"defaultCPU"`
		DefaultMachineType   string    `json:"defaultMachineType"`
		Created              time.Time `json:"created"`
		Updated              time.Time `json:"updated"`
		Name                 string    `json:"name"`
		DataDir              string    `json:"dataDir"`
		Resources            struct {
			Servers struct {
				Units     string `json:"units"`
				Max       int    `json:"max"`
				Allocated int    `json:"allocated"`
				Free      int    `json:"free"`
				Percent   any    `json:"percent"`
			} `json:"servers"`
			Memory struct {
				Units     string  `json:"units"`
				Max       int     `json:"max"`
				Allocated int     `json:"allocated"`
				Free      int     `json:"free"`
				Percent   float64 `json:"percent"`
			} `json:"memory"`
			CpuCores struct {
				Units     string  `json:"units"`
				Max       int     `json:"max"`
				Allocated int     `json:"allocated"`
				Free      int     `json:"free"`
				Percent   float64 `json:"percent"`
			} `json:"cpuCores"`
			LocalStorage struct {
				Enabled     int    `json:"enabled"`
				Name        string `json:"name"`
				StorageType int    `json:"storageType"`
				Units       string `json:"units"`
				Max         int    `json:"max"`
				Allocated   int    `json:"allocated"`
				Free        int    `json:"free"`
				Percent     int    `json:"percent"`
			} `json:"localStorage"`
			OtherStorage []any `json:"otherStorage"`
		} `json:"resources"`
	} `json:"hypervisor"`
	Owner struct {
		ID            int       `json:"id"`
		Admin         bool      `json:"adminTemp"`
		ExtRelationID any       `json:"extRelationId"`
		Name          string    `json:"name"`
		Email         string    `json:"email"`
		Timezone      string    `json:"timezone"`
		Suspended     bool      `json:"suspended"`
		TwoFactorAuth bool      `json:"twoFactorAuth"`
		Created       time.Time `json:"created"`
		Updated       time.Time `json:"updated"`
	} `json:"owner"`
	SshKeys []any `json:"sshKeys"`
	Tasks   struct {
		Active  bool `json:"active"`
		LastOn  any  `json:"lastOn"`
		Actions struct {
			Pending []any `json:"pending"`
		} `json:"actions"`
	} `json:"tasks"`
	RemoteState struct {
		State   string                `json:"state"`
		Running bool                  `json:"running"`
		Memory  RemoteStateMemoryInfo `json:"memory"`
		CPU     float64               `json:"cpu"`
		Agent   struct {
			OSInfo  RemoteStateOSInfo    `json:"osinfo"`
			FSInfo  []RemoteStateFSInfo  `json:"fsinfo"`
			NetInfo []RemoteStateNetInfo `json:"netinfo"`
			TZInfo  RemoteStateTZInfo    `json:"tzinfo"`
			Img     bool                 `json:"img"`
			Errors  []string             `json:"errors"`
		} `json:"agent"`
		XML struct {
			Custom   bool `json:"custom"`
			Priority bool `json:"priority"`
			Elevate  bool `json:"elevate"`
		} `json:"xml"`
		Disk    map[string]RemoteStateDiskStats `json:"disk"`
		Traffic struct {
			Total struct {
				RX    int64 `json:"rx"`
				TX    int64 `json:"tx"`
				Total int64 `json:"total"`
				SQL   bool  `json:"sql"`
			} `json:"total"`
			Interfaces []any `json:"interfaces"`
		} `json:"traffic"`
		Network map[string]RemoteStateNetworkStats `json:"network"`
		Errors  []any                              `json:"errors"`
	} `json:"-"` // 不自动解析 JSON，使用自定义函数
	RemoteStateRaw json.RawMessage `json:"remoteState"` // 原始 JSON 数据
}

// ==================== 用户管理相关结构体 ====================

// CreateUserRequest 创建用户请求结构体
type CreateUserRequest struct {
	Name                             string `json:"name"`                                       // 用户全名
	Email                            string `json:"email"`                                      // 邮箱地址
	ExtRelationID                    int    `json:"extRelationId"`                              // 关联 ID
	SelfService                      int    `json:"selfService,omitempty"`                      // 自助服务设置 (0=禁用, 1=按小时, 2=资源包, 3=按小时&资源包)
	SelfServiceHourlyCredit          bool   `json:"selfServiceHourlyCredit,omitempty"`          // 启用/禁用按小时自助服务的信用余额计费
	SelfServiceHourlyGroupProfiles   []int  `json:"selfServiceHourlyGroupProfiles,omitempty"`   // 按小时自助服务组配置文件 ID 数组
	SelfServiceResourceGroupProfiles []int  `json:"selfServiceResourceGroupProfiles,omitempty"` // 资源自助服务组配置文件 ID 数组
	SelfServiceHourlyResourcePack    int    `json:"selfServiceHourlyResourcePack,omitempty"`    // 按小时自助服务资源包 ID
	SendMail                         bool   `json:"sendMail,omitempty"`                         // 是否发送邮件通知
}

// CreateUserResponse 创建用户响应结构体
type CreateUserResponse struct {
	Data struct {
		ID            int    `json:"id"`                 // 用户 ID
		Name          string `json:"name"`               // 用户全名
		Email         string `json:"email"`              // 邮箱地址
		ExtRelationID int    `json:"extRelationId"`      // 关联 ID
		Password      string `json:"password,omitempty"` // 生成的密码（如果有）
	} `json:"data"`
}

// UserAuthenticationTokensRequest 用户认证令牌请求结构体
type UserAuthenticationTokensRequest struct {
	Name      string   `json:"name"`                 // 令牌名称
	Scopes    []string `json:"scopes"`               // 权限范围
	ExpiresAt string   `json:"expires_at,omitempty"` // 过期时间
}

// UserAuthenticationTokensResponse 用户认证令牌响应结构体
type UserAuthenticationTokensResponse struct {
	Data struct {
		Token     string `json:"token"`                // 生成的令牌
		Name      string `json:"name"`                 // 令牌名称
		ExpiresAt string `json:"expires_at,omitempty"` // 过期时间
	} `json:"data"`
}

// ResetUserPasswordRequest 重置用户密码请求结构体
type ResetUserPasswordRequest struct {
	Password string `json:"password,omitempty"` // 新密码（可选，不提供则自动生成）
	SendMail bool   `json:"sendMail,omitempty"` // 是否发送邮件通知
}

// ResetUserPasswordResponse 重置用户密码响应结构体
type ResetUserPasswordResponse struct {
	Data struct {
		Email    string `json:"email"`    // 用户邮箱
		Password string `json:"password"` // 新密码
	} `json:"data"`
}

// ServerUpdateRequest 服务器更新请求结构体
type ServerUpdateRequest struct {
	Name                 string `json:"name,omitempty"`                 // 服务器名称
	Hostname             string `json:"hostname,omitempty"`             // 主机名
	Memory               int    `json:"memory,omitempty"`               // 内存大小(MB)
	CpuCores             int    `json:"cpuCores,omitempty"`             // CPU 核心数
	Storage              int    `json:"storage,omitempty"`              // 存储大小(GB)
	Traffic              int    `json:"traffic,omitempty"`              // 流量限制(GB)
	NetworkSpeedInbound  int    `json:"networkSpeedInbound,omitempty"`  // 入站网络速度
	NetworkSpeedOutbound int    `json:"networkSpeedOutbound,omitempty"` // 出站网络速度
	BackupPlan           int    `json:"backupPlan,omitempty"`           // 备份计划 ID
}

// ==================== 包管理相关结构体 ====================

// CreatePackageRequest 创建包请求结构体
type CreatePackageRequest struct {
	Name                        string `json:"name"`                                  // 包名称
	Description                 string `json:"description,omitempty"`                 // 包描述
	Enabled                     bool   `json:"enabled"`                               // 是否启用
	Memory                      int    `json:"memory"`                                // 内存大小(MB)
	PrimaryStorage              int    `json:"primaryStorage"`                        // 主存储大小(GB)
	Traffic                     int    `json:"traffic"`                               // 流量限制(GB)
	CPUCores                    int    `json:"cpuCores"`                              // CPU 核心数
	PrimaryNetworkSpeedIn       int    `json:"primaryNetworkSpeedIn"`                 // 入站网络速度
	PrimaryNetworkSpeedOut      int    `json:"primaryNetworkSpeedOut"`                // 出站网络速度
	PrimaryDiskType             string `json:"primaryDiskType"`                       // 主磁盘类型
	BackupPlanID                int    `json:"backupPlanId,omitempty"`                // 备份计划 ID
	PrimaryStorageReadBytesSec  *int   `json:"primaryStorageReadBytesSec,omitempty"`  // 读取字节数/秒
	PrimaryStorageWriteBytesSec *int   `json:"primaryStorageWriteBytesSec,omitempty"` // 写入字节数/秒
	PrimaryStorageReadIopsSec   *int   `json:"primaryStorageReadIopsSec,omitempty"`   // 读取 IOPS/秒
	PrimaryStorageWriteIopsSec  *int   `json:"primaryStorageWriteIopsSec,omitempty"`  // 写入 IOPS/秒
	PrimaryStorageProfile       int    `json:"primaryStorageProfile"`                 // 主存储配置文件
	PrimaryNetworkProfile       int    `json:"primaryNetworkProfile"`                 // 主网络配置文件
}

// PackageResponse 包操作响应结构体
type PackageResponse struct {
	Data PackageInfo `json:"data"`
}

// PackageInfo 包信息结构体
type PackageInfo struct {
	ID                          int       `json:"id"`
	Name                        string    `json:"name"`
	Description                 *string   `json:"description"`
	Enabled                     bool      `json:"enabled"`
	Memory                      int       `json:"memory"`
	PrimaryStorage              int       `json:"primaryStorage"`
	Traffic                     int       `json:"traffic"`
	CPUCores                    int       `json:"cpuCores"`
	PrimaryNetworkSpeedIn       int       `json:"primaryNetworkSpeedIn"`
	PrimaryNetworkSpeedOut      int       `json:"primaryNetworkSpeedOut"`
	PrimaryDiskType             string    `json:"primaryDiskType"`
	BackupPlanID                int       `json:"backupPlanId"`
	PrimaryStorageReadBytesSec  *int      `json:"primaryStorageReadBytesSec"`
	PrimaryStorageWriteBytesSec *int      `json:"primaryStorageWriteBytesSec"`
	PrimaryStorageReadIopsSec   *int      `json:"primaryStorageReadIopsSec"`
	PrimaryStorageWriteIopsSec  *int      `json:"primaryStorageWriteIopsSec"`
	PrimaryStorageProfile       int       `json:"primaryStorageProfile"`
	PrimaryNetworkProfile       int       `json:"primaryNetworkProfile"`
	Created                     time.Time `json:"created"`
}

// ==================== 网络管理相关结构体 ====================

// IPv4Request IPv4 请求结构体
type IPv4Request struct {
	IP []string `json:"ip"` // IP 地址列表
}

// IPv6Request IPv6 请求结构体
type IPv6Request struct {
	IPv6 []string `json:"ipv6"` // IPv6 地址列表
}

// IPv6Response IPv6 响应结构体
type IPv6Response struct {
	Data struct {
		QueueID *int   `json:"queueId"`           // 队列 ID
		Message string `json:"message,omitempty"` // 响应消息
	} `json:"data"`
}

// SuspendServerRequest 挂起服务器请求结构体
type SuspendServerRequest struct {
	Reason string `json:"reason,omitempty"` // 挂起原因
}

// UpdateServerNameRequest 更新服务器名称请求结构体
type UpdateServerNameRequest struct {
	Name     string `json:"name"`               // 新名称
	Hostname string `json:"hostname,omitempty"` // 新主机名
}

// UpdateServerTrafficRequest 更新服务器流量请求结构体
type UpdateServerTrafficRequest struct {
	Traffic int `json:"traffic"` // 流量限制(GB)
}

// UpdateServerCPUThrottleRequest 更新服务器 CPU 限制请求结构体
type UpdateServerCPUThrottleRequest struct {
	CPUThrottle int `json:"cpuThrottle"` // CPU 限制百分比
}

// UpdateServerOwnerRequest 更新服务器所有权请求结构体
type UpdateServerOwnerRequest struct {
	NewOwnerID string `json:"newOwnerId"` // 新所有者 ID
}

// ==================== SSH 密钥管理相关结构体 ====================

// CreateSSHKeyRequest 创建 SSH 密钥请求结构体
type CreateSSHKeyRequest struct {
	Name      string `json:"name"`             // SSH 密钥名称
	PublicKey string `json:"publicKey"`        // 公钥内容
	UserID    int    `json:"userId,omitempty"` // 用户 ID
}

// SSHKeyResponse SSH 密钥响应结构体
type SSHKeyResponse struct {
	Data SSHKeyInfo `json:"data"`
}

// SSHKeyInfo SSH 密钥信息结构体
type SSHKeyInfo struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	PublicKey string `json:"publicKey"`
	UserID    int    `json:"userId"`
	Created   string `json:"created"`
	Updated   string `json:"updated"`
}

// ==================== 虚拟机管理程序相关结构体 ====================

// CreateHypervisorRequest 创建虚拟机管理程序请求结构体
type CreateHypervisorRequest struct {
	Name        string `json:"name"`                  // 管理程序名称
	IP          string `json:"ip"`                    // IP 地址
	Port        int    `json:"port"`                  // 端口
	SSHPort     int    `json:"sshPort,omitempty"`     // SSH 端口
	GroupID     int    `json:"groupId"`               // 所属组 ID
	MaxServers  int    `json:"maxServers,omitempty"`  // 最大服务器数
	MaxCpu      int    `json:"maxCpu,omitempty"`      // 最大 CPU
	MaxMemory   int    `json:"maxMemory,omitempty"`   // 最大内存
	Enabled     bool   `json:"enabled"`               // 是否启用
	Maintenance bool   `json:"maintenance,omitempty"` // 是否维护模式
	Token       string `json:"token,omitempty"`       // 认证令牌
}

// HypervisorResponse 虚拟机管理程序响应结构体
type HypervisorResponse struct {
	Data HypervisorInfo `json:"data"`
}

// HypervisorInfo 虚拟机管理程序信息结构体
type HypervisorInfo struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	IP          string `json:"ip"`
	Port        int    `json:"port"`
	SSHPort     int    `json:"sshPort"`
	GroupID     int    `json:"groupId"`
	MaxServers  int    `json:"maxServers"`
	MaxCpu      int    `json:"maxCpu"`
	MaxMemory   int    `json:"maxMemory"`
	Enabled     bool   `json:"enabled"`
	Maintenance bool   `json:"maintenance"`
	Created     string `json:"created"`
	Updated     string `json:"updated"`
}

// CreateHypervisorGroupRequest 创建虚拟机管理程序组请求结构体
type CreateHypervisorGroupRequest struct {
	Name             string `json:"name"`                       // 组名称
	Description      string `json:"description,omitempty"`      // 组描述
	Enabled          bool   `json:"enabled"`                    // 是否启用
	Default          bool   `json:"default,omitempty"`          // 是否默认
	DistributionType int    `json:"distributionType,omitempty"` // 分发类型
}

// HypervisorGroupResponse 虚拟机管理程序组响应结构体
type HypervisorGroupResponse struct {
	Data HypervisorGroupInfo `json:"data"`
}

// HypervisorGroupInfo 虚拟机管理程序组信息结构体
type HypervisorGroupInfo struct {
	ID               int    `json:"id"`
	Name             string `json:"name"`
	Description      string `json:"description"`
	Enabled          bool   `json:"enabled"`
	Default          bool   `json:"default"`
	DistributionType int    `json:"distributionType"`
	Created          string `json:"created"`
	Updated          string `json:"updated"`
}

// ==================== IP 块管理相关结构体 ====================

// CreateIPBlockRequest 创建 IP 块请求结构体
type CreateIPBlockRequest struct {
	Name        string `json:"name"`                  // IP 块名称
	Description string `json:"description,omitempty"` // 描述
	StartIP     string `json:"startIp"`               // 起始 IP
	EndIP       string `json:"endIp"`                 // 结束 IP
	Netmask     string `json:"netmask"`               // 子网掩码
	Gateway     string `json:"gateway"`               // 网关
	Type        string `json:"type"`                  // 类型
	Public      bool   `json:"public"`                // 是否公网
}

// IPBlockResponse IP 块响应结构体
type IPBlockResponse struct {
	Data IPBlockInfo `json:"data"`
}

// IPBlockInfo IP 块信息结构体
type IPBlockInfo struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	StartIP     string `json:"startIp"`
	EndIP       string `json:"endIp"`
	Netmask     string `json:"netmask"`
	Gateway     string `json:"gateway"`
	Type        string `json:"type"`
	Public      bool   `json:"public"`
	Created     string `json:"created"`
	Updated     string `json:"updated"`
}

// ==================== 防火墙管理相关结构体 ====================

// FirewallRuleRequest 防火墙规则请求结构体
type FirewallRuleRequest struct {
	Action      string `json:"action"`                // 动作: allow/deny
	Protocol    string `json:"protocol"`              // 协议: tcp/udp/icmp
	Port        string `json:"port,omitempty"`        // 端口
	Source      string `json:"source,omitempty"`      // 源地址
	Destination string `json:"destination,omitempty"` // 目标地址
	Comment     string `json:"comment,omitempty"`     // 注释
}

// FirewallResponse 防火墙操作响应结构体
type FirewallResponse struct {
	Data struct {
		QueueID *int   `json:"queueId"`           // 队列 ID
		Message string `json:"message,omitempty"` // 响应消息
	} `json:"data"`
}

// NetworkWhitelistRequest 网络白名单请求结构体
type NetworkWhitelistRequest struct {
	IP []string `json:"ip"` // IP 地址列表
}

// IPv4QtyRequest IPv4 数量请求结构体
type IPv4QtyRequest struct {
	Quantity int `json:"quantity"` // 数量
}

// ConnectResponse 连接测试响应结构体
type ConnectResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
}

// BackupPlanRequest 备份计划请求结构体
type BackupPlanRequest struct {
	PlanID int `json:"planId"` // 备份计划 ID
}

// CurrenciesResponse 货币响应结构体
type CurrenciesResponse struct {
	Data []CurrencyInfo `json:"data"`
}

// CurrencyInfo 货币信息结构体
type CurrencyInfo struct {
	ID      int    `json:"id"`
	Code    string `json:"code"`    // 货币代码 (USD, EUR 等)
	Name    string `json:"name"`    // 货币名称
	Symbol  string `json:"symbol"`  // 货币符号
	Rate    string `json:"rate"`    // 汇率
	Enabled bool   `json:"enabled"` // 是否启用
	Default bool   `json:"default"` // 是否默认
}

// ==================== RemoteState 详细结构体定义 ====================

// RemoteState remoteState 字段的结构体类型
type RemoteState struct {
	State   string                `json:"state"`
	Running bool                  `json:"running"`
	Memory  RemoteStateMemoryInfo `json:"memory"`
	CPU     float64               `json:"cpu"`
	Agent   struct {
		OSInfo  RemoteStateOSInfo    `json:"osinfo"`
		FSInfo  []RemoteStateFSInfo  `json:"fsinfo"`
		NetInfo []RemoteStateNetInfo `json:"netinfo"`
		TZInfo  RemoteStateTZInfo    `json:"tzinfo"`
		Img     bool                 `json:"img"`
		Errors  []string             `json:"errors"`
	} `json:"agent"`
	XML struct {
		Custom   bool `json:"custom"`
		Priority bool `json:"priority"`
		Elevate  bool `json:"elevate"`
	} `json:"xml"`
	Disk    map[string]RemoteStateDiskStats `json:"disk"`
	Traffic struct {
		Total struct {
			RX    int64 `json:"rx"`
			TX    int64 `json:"tx"`
			Total int64 `json:"total"`
			SQL   bool  `json:"sql"`
		} `json:"total"`
		Interfaces []any `json:"interfaces"`
	} `json:"traffic"`
	Network map[string]RemoteStateNetworkStats `json:"network"`
	Errors  []any                              `json:"errors"`
}

// UnmarshalJSON 自定义 JSON 解析方法
func (r *RemoteState) UnmarshalJSON(data []byte) error {
	// 解析为 map 以检查字段类型
	var rawData map[string]any
	if err := json.Unmarshal(data, &rawData); err != nil {
		return err
	}

	// 解析基本字段
	if state, exists := rawData["state"]; exists {
		if s, ok := state.(string); ok {
			r.State = s
		}
	}

	if running, exists := rawData["running"]; exists {
		if b, ok := running.(bool); ok {
			r.Running = b
		}
	}

	// 解析 Memory 字段 - 尝试解析为结构体，失败则保持空结构体
	if memory, exists := rawData["memory"]; exists {
		if memBytes, err := json.Marshal(memory); err == nil {
			json.Unmarshal(memBytes, &r.Memory)
		}
	}

	// 解析 CPU 字段 - 尝试解析为数值，失败则保持 0
	if cpu, exists := rawData["cpu"]; exists {
		switch v := cpu.(type) {
		case float64:
			r.CPU = v
		case int:
			r.CPU = float64(v)
		case int64:
			r.CPU = float64(v)
		}
	}

	// 解析 Agent 字段
	if agent, exists := rawData["agent"]; exists {
		if agentMap, ok := agent.(map[string]any); ok {
			// 操作系统信息（OSInfo）
			if osinfo, exists := agentMap["osinfo"]; exists {
				if osBytes, err := json.Marshal(osinfo); err == nil {
					json.Unmarshal(osBytes, &r.Agent.OSInfo)
				}
			}

			// 文件系统信息（FSInfo）
			if fsinfo, exists := agentMap["fsinfo"]; exists {
				if fsBytes, err := json.Marshal(fsinfo); err == nil {
					json.Unmarshal(fsBytes, &r.Agent.FSInfo)
				}
			}

			// 网络信息（NetInfo）
			if netinfo, exists := agentMap["netinfo"]; exists {
				if netBytes, err := json.Marshal(netinfo); err == nil {
					json.Unmarshal(netBytes, &r.Agent.NetInfo)
				}
			}

			// 时区信息（TZInfo）
			if tzinfo, exists := agentMap["tzinfo"]; exists {
				if tzBytes, err := json.Marshal(tzinfo); err == nil {
					json.Unmarshal(tzBytes, &r.Agent.TZInfo)
				}
			}

			// Img（标记）
			if img, exists := agentMap["img"]; exists {
				if b, ok := img.(bool); ok {
					r.Agent.Img = b
				}
			}

			// 错误信息（Errors）
			if errors, exists := agentMap["errors"]; exists {
				if errBytes, err := json.Marshal(errors); err == nil {
					json.Unmarshal(errBytes, &r.Agent.Errors)
				}
			}
		}
	}

	// 解析 XML 字段
	if xml, exists := rawData["xml"]; exists {
		if xmlBytes, err := json.Marshal(xml); err == nil {
			json.Unmarshal(xmlBytes, &r.XML)
		}
	}

	// 解析 Disk 字段
	if disk, exists := rawData["disk"]; exists {
		if diskBytes, err := json.Marshal(disk); err == nil {
			json.Unmarshal(diskBytes, &r.Disk)
		}
	}

	// 解析 Traffic 字段
	if traffic, exists := rawData["traffic"]; exists {
		if trafficBytes, err := json.Marshal(traffic); err == nil {
			json.Unmarshal(trafficBytes, &r.Traffic)
		}
	}

	// 解析 Network 字段
	if network, exists := rawData["network"]; exists {
		if networkBytes, err := json.Marshal(network); err == nil {
			json.Unmarshal(networkBytes, &r.Network)
		}
	}

	// 解析 Errors 字段
	if errors, exists := rawData["errors"]; exists {
		if errBytes, err := json.Marshal(errors); err == nil {
			json.Unmarshal(errBytes, &r.Errors)
		}
	}

	return nil
}

// GetRemoteState 获取解析后的 RemoteState
func (v *Server) GetRemoteState() (*RemoteState, error) {
	if len(v.RemoteStateRaw) == 0 {
		return &RemoteState{}, nil // 返回空结构体
	}

	var remoteState RemoteState
	if err := json.Unmarshal(v.RemoteStateRaw, &remoteState); err != nil {
		return &RemoteState{}, nil // 解析失败返回空结构体
	}

	return &remoteState, nil
}

// RemoteStateMemoryInfo 内存信息结构体
type RemoteStateMemoryInfo struct {
	MemTotal     int64  `json:"memtotal"`
	MemFree      int64  `json:"memfree"`
	MemAvailable int64  `json:"memavailable"`
	Buffers      int64  `json:"buffers"`
	Cached       int64  `json:"cached"`
	SReclaimable int64  `json:"sreclaimable"`
	Source       string `json:"_source"`
}

// UnmarshalJSON 自定义反序列化方法，处理 string 到 int64 的转换
func (m *RemoteStateMemoryInfo) UnmarshalJSON(data []byte) error {
	// 定义临时结构体用于接收原始数据
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	// 辅助函数：将接口值转换为 int64
	parseField := func(key string) int64 {
		if val, ok := raw[key]; ok {
			switch v := val.(type) {
			case string:
				// 尝试解析字符串为数字
				if num, err := strconv.ParseInt(v, 10, 64); err == nil {
					return num
				}
			case float64:
				// JSON 数字默认解析为 float64
				return int64(v)
			case int64:
				return v
			}
		}
		return 0
	}

	// 转换各个内存字段
	m.MemTotal = parseField("memtotal")
	m.MemFree = parseField("memfree")
	m.MemAvailable = parseField("memavailable")
	m.Buffers = parseField("buffers")
	m.Cached = parseField("cached")
	m.SReclaimable = parseField("sreclaimable")

	// Source 字段保持字符串类型
	if val, ok := raw["_source"]; ok {
		if str, ok := val.(string); ok {
			m.Source = str
		}
	}

	return nil
}

// RemoteStateOSInfo 操作系统信息结构体
type RemoteStateOSInfo struct {
	Name          string `json:"name"`
	KernelRelease string `json:"kernel-release"`
	Version       string `json:"version"`
	PrettyName    string `json:"pretty-name"`
	VersionID     string `json:"version-id"`
	KernelVersion string `json:"kernel-version"`
	Machine       string `json:"machine"`
	ID            string `json:"id"`
}

// RemoteStateFSInfo 文件系统信息结构体
type RemoteStateFSInfo struct {
	Name       string                `json:"name"`
	TotalBytes int64                 `json:"total-bytes"`
	Mountpoint string                `json:"mountpoint"`
	Disk       []RemoteStateDiskInfo `json:"disk"`
	UsedBytes  int64                 `json:"used-bytes"`
	Type       string                `json:"type"`
}

// RemoteStateDiskInfo 磁盘信息结构体
type RemoteStateDiskInfo struct {
	BusType       string                   `json:"bus-type"`
	Bus           int                      `json:"bus"`
	Unit          int                      `json:"unit"`
	PCIController RemoteStatePCIController `json:"pci-controller"`
	Dev           string                   `json:"dev"`
	Target        int                      `json:"target"`
}

// RemoteStatePCIController PCI 控制器信息结构体
type RemoteStatePCIController struct {
	Bus      int `json:"bus"`
	Slot     int `json:"slot"`
	Domain   int `json:"domain"`
	Function int `json:"function"`
}

// RemoteStateNetInfo 网络信息结构体
type RemoteStateNetInfo struct {
	Name            string                   `json:"name"`
	IPAddresses     []RemoteStateIPAddress   `json:"ip-addresses"`
	Statistics      RemoteStateNetStatistics `json:"statistics"`
	HardwareAddress string                   `json:"hardware-address"`
}

// RemoteStateIPAddress IP 地址信息结构体
type RemoteStateIPAddress struct {
	IPAddressType string `json:"ip-address-type"`
	IPAddress     string `json:"ip-address"`
	Prefix        int    `json:"prefix"`
}

// RemoteStateNetStatistics 网络统计信息结构体
type RemoteStateNetStatistics struct {
	TxPackets int64 `json:"tx-packets"`
	TxErrs    int64 `json:"tx-errs"`
	RxBytes   int64 `json:"rx-bytes"`
	RxDropped int64 `json:"rx-dropped"`
	RxPackets int64 `json:"rx-packets"`
	RxErrs    int64 `json:"rx-errs"`
	TxBytes   int64 `json:"tx-bytes"`
	TxDropped int64 `json:"tx-dropped"`
}

// RemoteStateTZInfo 时区信息结构体
type RemoteStateTZInfo struct {
	Zone   string `json:"zone"`
	Offset int    `json:"offset"`
}

// RemoteStateDiskStats 磁盘统计信息结构体
type RemoteStateDiskStats struct {
	Name       string `json:"name"`
	RdReqs     int64  `json:"rd.reqs"`
	RdBytes    int64  `json:"rd.bytes"`
	RdTimes    int64  `json:"rd.times"`
	WrReqs     int64  `json:"wr.reqs"`
	WrBytes    int64  `json:"wr.bytes"`
	WrTimes    int64  `json:"wr.times"`
	FlReqs     int64  `json:"fl.reqs"`
	FlTimes    int64  `json:"fl.times"`
	Allocation int64  `json:"allocation"`
	Capacity   int64  `json:"capacity"`
	Physical   int64  `json:"physical"`
}

// UnmarshalJSON 自定义反序列化方法，处理 string 到 int64 的转换
func (d *RemoteStateDiskStats) UnmarshalJSON(data []byte) error {
	// 定义临时结构体用于接收原始数据
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	// 辅助函数：将接口值转换为 int64
	parseField := func(key string) int64 {
		if val, ok := raw[key]; ok {
			switch v := val.(type) {
			case string:
				// 尝试解析字符串为数字
				if num, err := strconv.ParseInt(v, 10, 64); err == nil {
					return num
				}
			case float64:
				// JSON 数字默认解析为 float64
				return int64(v)
			case int64:
				return v
			}
		}
		return 0
	}

	// Name 字段保持字符串类型
	if val, ok := raw["name"]; ok {
		if str, ok := val.(string); ok {
			d.Name = str
		}
	}

	// 转换各个磁盘统计字段
	d.RdReqs = parseField("rd.reqs")
	d.RdBytes = parseField("rd.bytes")
	d.RdTimes = parseField("rd.times")
	d.WrReqs = parseField("wr.reqs")
	d.WrBytes = parseField("wr.bytes")
	d.WrTimes = parseField("wr.times")
	d.FlReqs = parseField("fl.reqs")
	d.FlTimes = parseField("fl.times")
	d.Allocation = parseField("allocation")
	d.Capacity = parseField("capacity")
	d.Physical = parseField("physical")

	return nil
}

// RemoteStateNetworkStats 网络统计信息结构体
type RemoteStateNetworkStats struct {
	Name    string `json:"name"`
	RxBytes int64  `json:"rx.bytes"`
	RxPkts  int64  `json:"rx.pkts"`
	RxErrs  int64  `json:"rx.errs"`
	RxDrop  int64  `json:"rx.drop"`
	TxBytes int64  `json:"tx.bytes"`
	TxPkts  int64  `json:"tx.pkts"`
	TxErrs  int64  `json:"tx.errs"`
	TxDrop  int64  `json:"tx.drop"`
}

// UnmarshalJSON 自定义反序列化方法，处理 string 到 int64 的转换
func (n *RemoteStateNetworkStats) UnmarshalJSON(data []byte) error {
	// 定义临时结构体用于接收原始数据
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	// 辅助函数：将接口值转换为 int64
	parseField := func(key string) int64 {
		if val, ok := raw[key]; ok {
			switch v := val.(type) {
			case string:
				// 尝试解析字符串为数字
				if num, err := strconv.ParseInt(v, 10, 64); err == nil {
					return num
				}
			case float64:
				// JSON 数字默认解析为 float64
				return int64(v)
			case int64:
				return v
			}
		}
		return 0
	}

	// Name 字段保持字符串类型
	if val, ok := raw["name"]; ok {
		if str, ok := val.(string); ok {
			n.Name = str
		}
	}

	// 转换各个网络统计字段
	n.RxBytes = parseField("rx.bytes")
	n.RxPkts = parseField("rx.pkts")
	n.RxErrs = parseField("rx.errs")
	n.RxDrop = parseField("rx.drop")
	n.TxBytes = parseField("tx.bytes")
	n.TxPkts = parseField("tx.pkts")
	n.TxErrs = parseField("tx.errs")
	n.TxDrop = parseField("tx.drop")

	return nil
}

// RebuildVPS 重建 VPS 请求结构体
type RebuildVPS struct {
	VPSID             int    `json:"vpsid"`             // VPS ID（虚拟服务器 ID）
	OperatingSystemID int    `json:"operatingSystemId"` // 操作系统 ID
	Name              string `json:"name"`              // 服务器名称
	Hostname          string `json:"hostname"`          // 主机名
	SshKeys           []int  `json:"sshKeys"`           // SSH 密钥列表
	VNC               bool   `json:"vnc"`               // 是否启用 VNC
	IPv6              bool   `json:"ipv6"`              // 是否启用 IPv6
	Swap              int    `json:"swap"`              // 交换空间大小(MB)
	Email             bool   `json:"email"`             // 是否发送邮件通知
}

// VPSInfoStatus VPS 状态信息
type VPSInfoStatus map[int]struct {
	Status int `json:"status"`
}

// ==================== 虚拟化程序信息结构体 ====================

// HypervisorsInfo 虚拟化程序信息结构体（带 Data 包装）
type HypervisorsInfo struct {
	Data HypervisorData `json:"data"`
}

// VNCResponse VNC 操作响应结构体
type VNCResponse struct {
	Data struct {
		Vnc struct {
			IP       string  `json:"ip"`       // VNC 服务器 IP 地址
			Hostname *string `json:"hostname"` // VNC 主机名（可为空）
			Port     int     `json:"port"`     // VNC 端口号
			Password string  `json:"password"` // VNC 连接密码
			Enabled  bool    `json:"enabled"`  // VNC 是否启用
		} `json:"vnc"`
		QueueID *int `json:"queueId"` // 队列 ID（可为空）
	} `json:"data"`
}

// HypervisorData 虚拟化程序核心数据结构体（直接访问）
type HypervisorData struct {
	ID           int    `json:"id"`
	Commissioned int    `json:"commissioned"`
	Ip           string `json:"ip"`
	Hostname     any    `json:"hostname"`
	SshPort      int    `json:"sshPort"`
	Name         string `json:"name"`
	Maintenance  bool   `json:"maintenance"`
	Enabled      bool   `json:"enabled"`
	Group        struct {
		ID               int       `json:"id"`
		Name             string    `json:"name"`
		Description      any       `json:"description"`
		Default          bool      `json:"default"`
		Enabled          bool      `json:"enabled"`
		DistributionType int       `json:"distributionType"`
		Created          time.Time `json:"created"`
		Updated          time.Time `json:"updated"`
	} `json:"group"`
	EncryptedToken string    `json:"encryptedToken"`
	MaxServers     int       `json:"maxServers"`
	MaxCpu         int       `json:"maxCpu"`
	MaxMemory      int       `json:"maxMemory"`
	Created        time.Time `json:"created"`
	Updated        time.Time `json:"updated"`
	Networks       []struct {
		ID      int       `json:"id"`
		Type    string    `json:"type"`
		Bridge  string    `json:"bridge"`
		Primary bool      `json:"primary"`
		Default bool      `json:"default"`
		Created time.Time `json:"created"`
		Updated time.Time `json:"updated"`
	} `json:"networks"`
}

// ==================== 媒体管理结构体 ====================

// ISOInfo ISO 信息结构体
type ISOInfo struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Filename  string    `json:"filename"`
	Size      int64     `json:"size"`
	Path      string    `json:"path"`
	URL       string    `json:"url"`
	Checksum  string    `json:"checksum"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateISORequest 创建 ISO 请求结构体
type CreateISORequest struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Checksum string `json:"checksum,omitempty"`
}

// ISOResponse ISO 响应结构体
type ISOResponse struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Filename  string    `json:"filename"`
	Size      int64     `json:"size"`
	Path      string    `json:"path"`
	URL       string    `json:"url"`
	Checksum  string    `json:"checksum"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TemplateInfo 模板信息结构体
type TemplateInfo struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	OS           string    `json:"os"`
	Version      string    `json:"version"`
	Architecture string    `json:"architecture"`
	MinMemory    int       `json:"min_memory"`
	MinStorage   int       `json:"min_storage"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ==================== DNS 管理结构体 ====================

// DNSServiceInfo DNS 服务信息结构体
type DNSServiceInfo struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Domain    string    `json:"domain"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateDNSServiceRequest 创建 DNS 服务请求结构体
type CreateDNSServiceRequest struct {
	Name        string `json:"name"`
	Domain      string `json:"domain"`
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

// DNSServiceResponse DNS 服务响应结构体
type DNSServiceResponse struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Domain      string    `json:"domain"`
	Type        string    `json:"type"`
	Status      string    `json:"status"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ==================== 服务器相关结构体补充 ====================

// ServerBackupInfo 服务器备份信息结构体
type ServerBackupInfo struct {
	ID          int       `json:"id"`
	ServerID    int       `json:"server_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Size        int64     `json:"size"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ServerTemplateInfo 服务器模板信息结构体
type ServerTemplateInfo struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	OS          string `json:"os"`
	Version     string `json:"version"`
	Available   bool   `json:"available"`
}

// ServerTrafficInfo 服务器流量信息结构体
type ServerTrafficInfo struct {
	ServerID    int       `json:"server_id"`
	Inbound     int64     `json:"inbound"`
	Outbound    int64     `json:"outbound"`
	Total       int64     `json:"total"`
	Limit       int64     `json:"limit"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
}

// UpdateServerPlanResponse 更新服务器计划响应结构体
type UpdateServerPlanResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// UpdateServerBackupPlanResponse 更新服务器备份计划响应结构体
type UpdateServerBackupPlanResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// ServerPowerResponse 服务器电源操作响应结构体
type ServerPowerResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	TaskID  int    `json:"task_id,omitempty"`
}

type ServerRestartResponse struct {
	Data struct {
		QueueID int `json:"queueId"`
	} `json:"data"`
}

// ==================== IP 块 IPv4 相关结构体 ====================

// IPv4Info IPv4 信息结构体
type IPv4Info struct {
	ID        int    `json:"id"`
	IPAddress string `json:"ip_address"`
	Netmask   string `json:"netmask"`
	Gateway   string `json:"gateway"`
	Status    string `json:"status"`
	Assigned  bool   `json:"assigned"`
	ServerID  int    `json:"server_id,omitempty"`
}

// CreateIPv4Request 创建 IPv4 请求结构体
type CreateIPv4Request struct {
	IPAddress string `json:"ip_address"`
	Netmask   string `json:"netmask"`
	Gateway   string `json:"gateway"`
}

// IPv4Response IPv4 响应结构体
type IPv4Response struct {
	ID        int    `json:"id"`
	IPAddress string `json:"ip_address"`
	Netmask   string `json:"netmask"`
	Gateway   string `json:"gateway"`
	Status    string `json:"status"`
	Assigned  bool   `json:"assigned"`
	ServerID  int    `json:"server_id,omitempty"`
}

// ==================== 防火墙相关结构体补充 ====================

// FirewallInfo 防火墙信息结构体
type FirewallInfo struct {
	Enabled   bool               `json:"enabled"`
	Interface string             `json:"interface"`
	Rules     []FirewallRuleInfo `json:"rules"`
}

// FirewallRuleInfo 防火墙规则信息结构体
type FirewallRuleInfo struct {
	ID          int    `json:"id"`
	Action      string `json:"action"`
	Protocol    string `json:"protocol"`
	SourceIP    string `json:"source_ip"`
	SourcePort  string `json:"source_port"`
	DestPort    string `json:"dest_port"`
	Description string `json:"description"`
}

// UpdateFirewallRequest 更新防火墙请求结构体
type UpdateFirewallRequest struct {
	Enabled bool `json:"enabled"`
}

// NetworkWhitelistInfo 网络白名单信息结构体
type NetworkWhitelistInfo struct {
	IPAddresses []string `json:"ip_addresses"`
	Description string   `json:"description"`
}

// UpdateIPv4QuantityResponse 更新 IPv4 数量响应结构体
type UpdateIPv4QuantityResponse struct {
	Success     bool   `json:"success"`
	Message     string `json:"message"`
	NewQuantity int    `json:"new_quantity"`
}

// ==================== 虚拟机管理程序组资源结构体 ====================

// HypervisorGroupResourceInfo 虚拟机管理程序组资源信息结构体
type HypervisorGroupResourceInfo struct {
	TotalMemory   int `json:"total_memory"`
	UsedMemory    int `json:"used_memory"`
	TotalStorage  int `json:"total_storage"`
	UsedStorage   int `json:"used_storage"`
	TotalCPUCores int `json:"total_cpu_cores"`
	UsedCPUCores  int `json:"used_cpu_cores"`
	TotalServers  int `json:"total_servers"`
	ActiveServers int `json:"active_servers"`
}

// ==================== 用户外部关系结构体 ====================

// UserByExtRelationInfo 通过外部关系获取的用户信息结构体
type UserByExtRelationInfo struct {
	ID            int       `json:"id"`
	Username      string    `json:"username"`
	Email         string    `json:"email"`
	FirstName     string    `json:"first_name"`
	LastName      string    `json:"last_name"`
	ExtRelationID string    `json:"ext_relation_id"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// ==================== 自助服务相关结构体 ====================

// SelfServiceCreditInfo 自助服务信用信息结构体
type SelfServiceCreditInfo struct {
	ID          int       `json:"id"`
	UserID      int       `json:"user_id"`
	Balance     float64   `json:"balance"`
	Currency    string    `json:"currency"`
	LastUpdated time.Time `json:"last_updated"`
	CreatedAt   time.Time `json:"created_at"`
}

// SelfServiceHourlyGroupProfileInfo 自助服务按小时组配置文件信息结构体
type SelfServiceHourlyGroupProfileInfo struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Rate        float64   `json:"rate"`
	Currency    string    `json:"currency"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SelfServiceResourceGroupProfileInfo 自助服务资源组配置文件信息结构体
type SelfServiceResourceGroupProfileInfo struct {
	ID          int            `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Resources   map[string]any `json:"resources"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// SelfServiceResourcePackInfo 自助服务资源包信息结构体
type SelfServiceResourcePackInfo struct {
	ID          int            `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	UserID      int            `json:"user_id"`
	Status      string         `json:"status"`
	Resources   map[string]any `json:"resources"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// SelfServiceHourlyStatsInfo 自助服务按小时统计信息结构体
type SelfServiceHourlyStatsInfo struct {
	UserID      int       `json:"user_id"`
	TotalHours  float64   `json:"total_hours"`
	TotalCost   float64   `json:"total_cost"`
	Currency    string    `json:"currency"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
}

// SelfServiceAccessInfo 自助服务访问信息结构体
type SelfServiceAccessInfo struct {
	UserID      int  `json:"user_id"`
	SelfService int  `json:"self_service"`
	Enabled     bool `json:"enabled"`
}

// SelfServiceReportInfo 自助服务报告信息结构体
type SelfServiceReportInfo struct {
	UserID      int            `json:"user_id"`
	ReportType  string         `json:"report_type"`
	Data        map[string]any `json:"data"`
	GeneratedAt time.Time      `json:"generated_at"`
}

// SelfServiceUsageInfo 自助服务使用情况信息结构体
type SelfServiceUsageInfo struct {
	UserID       int            `json:"user_id"`
	ResourceType string         `json:"resource_type"`
	Usage        map[string]any `json:"usage"`
	Period       string         `json:"period"`
	LastUpdated  time.Time      `json:"last_updated"`
}

// SelfServiceResourcePackServersInfo 自助服务资源包服务器信息结构体
type SelfServiceResourcePackServersInfo struct {
	PackID    int    `json:"pack_id"`
	ServerIDs []int  `json:"server_ids"`
	Status    string `json:"status"`
}

// SelfServiceCurrencyInfo 自助服务货币信息结构体
type SelfServiceCurrencyInfo struct {
	ID           int     `json:"id"`
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	Symbol       string  `json:"symbol"`
	ExchangeRate float64 `json:"exchange_rate"`
	IsDefault    bool    `json:"is_default"`
}
