package types

import "time"

type IPList struct {
	Data []struct {
		ID   int    `json:"id"`
		Type int    `json:"type"`
		Name string `json:"name"`
		IPv4 struct {
			Gateway   *string `json:"gateway"`
			Netmask   *string `json:"netmask"`
			Resolvers struct {
				Primary   *string `json:"primary"`
				Secondary *string `json:"secondary"`
			} `json:"resolvers"`
			Total     int `json:"total"`
			UsedTotal int `json:"usedTotal"`
			FreeTotal int `json:"freeTotal"`
		} `json:"ipv4"`
		IPv6 struct {
			Gateway   *string `json:"gateway"`
			Resolvers struct {
				Primary   *string `json:"primary"`
				Secondary *string `json:"secondary"`
			} `json:"resolvers"`
			Subnet           *string `json:"subnet"`
			From             int     `json:"from"`
			To               int     `json:"to"`
			Restricted       []any   `json:"restricted"`
			Total            int     `json:"total"`
			GeneratedTotal   int     `json:"generatedTotal"`
			UsedTotal        int     `json:"usedTotal"`
			FreeTotal        int     `json:"freeTotal"`
			FreeGenerated    int     `json:"freeGenerated"`
			BlacklistedTotal int     `json:"blacklistedTotal"`
		} `json:"ipv6"`
		RdnsType       int       `json:"rdnsType"`
		RdnsZoneID     *int      `json:"rdnsZoneId"`
		NetworkProfile int       `json:"networkProfile"`
		RouteBlock     *int      `json:"routeBlock"`
		Dhcp           int       `json:"dhcp"`
		Enabled        bool      `json:"enabled"`
		Created        time.Time `json:"created"`
		Updated        time.Time `json:"updated"`
	} `json:"data"`
	CurrentPage  int    `json:"current_page"`
	FirstPageUrl string `json:"first_page_url"`
	From         int    `json:"from"`
	LastPage     int    `json:"last_page"`
	LastPageUrl  string `json:"last_page_url"`
	NextPageUrl  string `json:"next_page_url"`
	Path         string `json:"path"`
	PerPage      int    `json:"per_page"`
	PrevPageUrl  any    `json:"prev_page_url"`
	To           int    `json:"to"`
	Total        int    `json:"total"`
}
