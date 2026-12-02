package bls

type ListTaskRequest struct {
	TaskIDPattern       *string `json:"-"`
	TaskNamePattern     *string `json:"-"`
	LogStoreNamePattern *string `json:"-"`
	LogStoreName        *string `json:"-"`
	Project             *string `json:"-"`
	TaskStatus          *string `json:"-"`
	OnlyTaskStatus      *bool   `json:"-"`
	OrderBy             *string `json:"-"`
	OrderDir            *string `json:"-"`
	Offset              *int32  `json:"-"`
	Size                *int32  `json:"-"`
	TagKey              *string `json:"-"`
	TagValue            *string `json:"-"`
}
