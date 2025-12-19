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
