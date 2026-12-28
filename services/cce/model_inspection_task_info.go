package cce

type InspectionTaskInfo struct {
	TaskId           *string `json:"taskId,omitempty"`
	InspectionType   *string `json:"inspectionType,omitempty"`
	InspectionStatus *string `json:"inspectionStatus,omitempty"`
	InspectStartTime *string `json:"inspectStartTime,omitempty"`
	InspectEndTime   *string `json:"inspectEndTime,omitempty"`
}
