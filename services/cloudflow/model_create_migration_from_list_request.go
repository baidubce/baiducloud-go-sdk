package cloudflow

type CreateMigrationFromListRequest struct {
	Name                   *string                 `json:"name,omitempty"`
	ScheduleStartTime      *int32                  `json:"scheduleStartTime,omitempty"`
	Strategy               *string                 `json:"strategy,omitempty"`
	SourceConfig           *ListSourceConfig       `json:"sourceConfig,omitempty"`
	DestinationConfig      *DestinationConfig      `json:"destinationConfig,omitempty"`
	Qps                    *int32                  `json:"qps,omitempty"`
	PerformanceSetting     []*PerformanceSetting   `json:"performanceSetting,omitempty"`
	MigrationType          *MigrationType          `json:"migrationType,omitempty"`
	MigrationMode          *string                 `json:"migrationMode,omitempty"`
	DailySchedule          *DailySchedule          `json:"dailySchedule,omitempty"`
	ValidationMethodConfig *ValidationMethodConfig `json:"validationMethodConfig,omitempty"`
	ReportLocation         *string                 `json:"reportLocation,omitempty"`
	AgentName              *string                 `json:"agentName,omitempty"`
}
