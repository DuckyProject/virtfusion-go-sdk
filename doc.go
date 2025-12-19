// Package virtfusion 提供 VirtFusion 面板 API 的 Go SDK。
//
// 推荐用法：
//
//	ctx := context.Background()
//	client, err := virtfusion.NewClient("https://panel.example.com", "token", virtfusion.WithHypervisorID(1))
//	if err != nil { ... }
//	server, err := client.Servers.GetServer(ctx, "123")
package virtfusion
