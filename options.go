package virtfusion

import "net/http"

type Option func(*Client)

func WithHypervisorID(id int) Option {
	return func(c *Client) {
		c.HypervisorID = id
	}
}

func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		c.httpConfig.httpClient = httpClient
	}
}

// WithInsecureSkipVerifyForIP 控制当 endpoint 的 host 是 IP 地址时是否跳过 TLS 证书校验。
// 默认为 true（保持旧行为）。
func WithInsecureSkipVerifyForIP(enabled bool) Option {
	return func(c *Client) {
		c.httpConfig.insecureSkipVerifyForIP = enabled
	}
}
