package aihc

type DeployConf struct {
	CanaryStrategy *CanaryStrategyConf `json:"canaryStrategy,omitempty"`
	Schedule       *ScheduleConf       `json:"schedule,omitempty"`
}
