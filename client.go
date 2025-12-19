package virtfusion

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/DuckyProject/virtfusion-go-sdk/backups"
	"github.com/DuckyProject/virtfusion-go-sdk/dns"
	"github.com/DuckyProject/virtfusion-go-sdk/general"
	"github.com/DuckyProject/virtfusion-go-sdk/hypervisorgroups"
	"github.com/DuckyProject/virtfusion-go-sdk/hypervisors"
	"github.com/DuckyProject/virtfusion-go-sdk/ip"
	"github.com/DuckyProject/virtfusion-go-sdk/ipblocks"
	"github.com/DuckyProject/virtfusion-go-sdk/media"
	"github.com/DuckyProject/virtfusion-go-sdk/packages"
	"github.com/DuckyProject/virtfusion-go-sdk/queue"
	"github.com/DuckyProject/virtfusion-go-sdk/selfservice"
	"github.com/DuckyProject/virtfusion-go-sdk/servers"
	"github.com/DuckyProject/virtfusion-go-sdk/sshkeys"
	"github.com/DuckyProject/virtfusion-go-sdk/stats"
	"github.com/DuckyProject/virtfusion-go-sdk/users"
)

// Client 是 VirtFusion API 客户端。
type Client struct {
	Token        string
	Endpoint     string
	HypervisorID int

	baseURL *url.URL

	Backups          *backups.Service
	DNS              *dns.Service
	General          *general.Service
	HypervisorGroups *hypervisorgroups.Service
	Hypervisors      *hypervisors.Service
	IPBlocks         *ipblocks.Service
	IP               *ip.Service
	Media            *media.Service
	Packages         *packages.Service
	Queue            *queue.Service
	SelfService      *selfservice.Service
	Servers          *servers.Service
	SSHKeys          *sshkeys.Service
	Stats            *stats.Service
	Users            *users.Service

	httpConfig httpConfig
}

func NewClient(endpoint, token string, opts ...Option) (*Client, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(endpoint), "/")
	if trimmed == "" {
		return nil, fmt.Errorf("endpoint 不能为空")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("解析 endpoint 失败: %w", err)
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("endpoint 必须包含 scheme/host，例如 https://example.com")
	}

	c := &Client{
		Token:      strings.TrimSpace(token),
		Endpoint:   trimmed,
		baseURL:    parsed,
		httpConfig: defaultHTTPConfig(),
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.httpConfig.httpClient == nil {
		c.httpConfig.httpClient = defaultHTTPConfig().httpClient
	}

	c.Backups = backups.New(c)
	c.DNS = dns.New(c)
	c.General = general.New(c)
	c.HypervisorGroups = hypervisorgroups.New(c)
	c.Hypervisors = hypervisors.New(c, c.HypervisorID)
	c.IPBlocks = ipblocks.New(c)
	c.IP = ip.New(c)
	c.Media = media.New(c)
	c.Packages = packages.New(c)
	c.Queue = queue.New(c)
	c.SelfService = selfservice.New(c)
	c.Servers = servers.New(c, c.HypervisorID)
	c.SSHKeys = sshkeys.New(c)
	c.Stats = stats.New(c)
	c.Users = users.New(c)

	return c, nil
}
