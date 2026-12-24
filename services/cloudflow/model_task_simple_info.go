package cloudflow

type TaskSimpleInfo struct {
	TaskID        *string `json:"taskID,omitempty"`
	Name          *string `json:"name,omitempty"`
	RunningStatus *string `json:"runningStatus,omitempty"`
}
