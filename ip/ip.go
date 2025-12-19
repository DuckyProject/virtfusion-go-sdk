package ip

import (
	"context"

	"github.com/DuckyProject/virtfusion-go-sdk/types"
)

func (s *Service) ListIPBlocksPaged(ctx context.Context) (list IPList, err error) {
	err = s.caller.Call(ctx, "/api/v1/connectivity/ipblocks", "GET", nil, &list)
	return list, err
}

type IPList = types.IPList
