package hypervisors

import "github.com/DuckyProject/virtfusion-go-sdk/internal/caller"

type Service struct {
	caller       caller.Caller
	hypervisorID int
}

func New(c caller.Caller, hypervisorID int) *Service {
	return &Service{caller: c, hypervisorID: hypervisorID}
}
