package stats

import (
	"context"
	"fmt"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

func (s *Service) GetStats(ctx context.Context, vpsuuid string, pointWidth int64, startTime int64, endTime int64) (result types.Stats, err error) {
	var path string
	if startTime == 0 || endTime == 0 {
		path = fmt.Sprintf("/api-stats/stats/%s?point_width=%d", vpsuuid, pointWidth)
	} else {
		path = fmt.Sprintf("/api-stats/stats/%s?point_width=%d&start_time=%d&end_time=%d", vpsuuid, pointWidth, startTime, endTime)
	}
	err = s.caller.Call(ctx, path, "GET", nil, &result)
	return
}
