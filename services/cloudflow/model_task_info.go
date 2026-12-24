package cloudflow

type TaskInfo struct {
	TaskID                 *string                 `json:"taskID,omitempty"`
	Name                   *string                 `json:"name,omitempty"`
	RunningStatus          *string                 `json:"runningStatus,omitempty"`
	ScheduleStartTime      *int32                  `json:"scheduleStartTime,omitempty"`
	Strategy               *string                 `json:"strategy,omitempty"`
	SourceConfig           *SourceConfigInfo       `json:"sourceConfig,omitempty"`
	DestinationConfig      *DestinationConfigInfo  `json:"destinationConfig,omitempty"`
	Qps                    *int32                  `json:"qps,omitempty"`
	PerformanceSetting     []*PerformanceSetting   `json:"performanceSetting,omitempty"`
	NotIncludeContent      []*string               `json:"notIncludeContent,omitempty"`
	MigrationType          *MigrationType          `json:"migrationType,omitempty"`
	MigrationMode          *string                 `json:"migrationMode,omitempty"`
	MigMode                *string                 `json:"migMode,omitempty"`
	DailySchedule          *DailySchedule          `json:"dailySchedule,omitempty"`
	CreateTime             *int32                  `json:"createTime,omitempty"`
	TaskStartTime          *int32                  `json:"taskStartTime,omitempty"`
	UpdateTime             *int32                  `json:"updateTime,omitempty"`
	FinishedCount          *int32                  `json:"finishedCount,omitempty"`
	FailedCount            *int32                  `json:"failedCount,omitempty"`
	FinishedBytes          *int32                  `json:"finishedBytes,omitempty"`
	TotalCount             *int32                  `json:"totalCount,omitempty"`
	TotalBytes             *int32                  `json:"totalBytes,omitempty"`
	ValidationResult       *ValidationResult       `json:"validationResult,omitempty"`
	ValidationMethodConfig *ValidationMethodConfig `json:"validationMethodConfig,omitempty"`
	AgentName              *string                 `json:"agentName,omitempty"`
	AgentAssignPending     *bool                   `json:"agentAssignPending,omitempty"`
}
