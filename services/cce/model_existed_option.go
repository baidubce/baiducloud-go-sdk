package cce

type ExistedOption struct {
	ExistedTask *bool   `json:"existedTask,omitempty"`
	TaskId      *string `json:"taskId,omitempty"`
}
