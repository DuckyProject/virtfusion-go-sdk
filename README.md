# virtfusion-go-sdk

一个面向 VirtFusion 面板 API 的 Go SDK（基于 `Client` + 服务分组的调用方式）。

## Star History

[![Star History Chart](https://api.star-history.com/svg?repos=DuckyProject/virtfusion-go-sdk&type=date&legend=top-left)](https://www.star-history.com/#DuckyProject/virtfusion-go-sdk&type=date&legend=top-left)

## 安装

Go 版本要求：`go1.24` 及以上。

```bash
go get github.com/DuckyProject/virtfusion-go-sdk@latest
```

## 快速开始

```go
package main

import (
	"context"
	"fmt"
	"log"

	virtfusion "github.com/DuckyProject/virtfusion-go-sdk"
)

func main() {
	ctx := context.Background()
	client, err := virtfusion.NewClient(
		"https://panel.example.com",
		"your-token",
		virtfusion.WithHypervisorID(1),
	)
	if err != nil {
		log.Fatal(err)
	}

	resp, pingErr := client.General.Ping(ctx)
	if pingErr != nil {
		log.Fatal(pingErr)
	}
	fmt.Printf("ping: %+v\n", resp)
}
```

## 服务分组

- `client.Servers`：服务器（含电源/网络/防火墙/流量等）
- `client.Users`：用户
- `client.SSHKeys`：SSH 密钥
- `client.Media`：ISO / 模板
- `client.IPBlocks`：IP Block
- `client.Hypervisors` / `client.HypervisorGroups`
- `client.Queue`：队列任务
- `client.SelfService`：自助服务
- `client.Backups`：备份
- `client.Stats`：统计
