package cloudflow

type CreateMigrationTaskRequest struct {
	Name                   *string                 `json:"name,omitempty"`
	ScheduleStartTime      *int32                  `json:"scheduleStartTime,omitempty"`
	Strategy               *string                 `json:"strategy,omitempty"`
	SourceConfig           *SourceConfig           `json:"sourceConfig,omitempty"`
	DestinationConfig      *DestinationConfig      `json:"destinationConfig,omitempty"`
	Qps                    *int32                  `json:"qps,omitempty"`
	PerformanceSetting     []*PerformanceSetting   `json:"performanceSetting,omitempty"`
	NotIncludeContent      []*string               `json:"notIncludeContent,omitempty"`
	MigrationType          *MigrationType          `json:"migrationType,omitempty"`
	MigrationMode          *string                 `json:"migrationMode,omitempty"`
	DailySchedule          *DailySchedule          `json:"dailySchedule,omitempty"`
	ValidationMethodConfig *ValidationMethodConfig `json:"validationMethodConfig,omitempty"`
	AgentName              *string                 `json:"agentName,omitempty"`
}
