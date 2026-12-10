package cronjob

import (
	"github.com/flf21/s-ui/logger"
	"github.com/flf21/s-ui/service"
)

type DepleteJob struct {
	service.ClientService
	service.ConfigService
}

func NewDepleteJob() *DepleteJob {
	return new(DepleteJob)
}

func (s *DepleteJob) Run() {
	inboundIds, err := s.ClientService.DepleteClients()
	if err != nil {
		logger.Warning("Disable depleted users failed: ", err)
		return
	}
	if len(inboundIds) > 0 {
		err := s.ConfigService.RestartCore()
		if err != nil {
			logger.Error("unable to restart core after depleting clients: ", err)
		}
	}
}
