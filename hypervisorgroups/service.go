package hypervisorgroups

import "github.com/DuckyProject/virtfusion-go-sdk/internal/caller"

type Service struct {
	caller caller.Caller
}

func New(c caller.Caller) *Service {
	return &Service{caller: c}
}
