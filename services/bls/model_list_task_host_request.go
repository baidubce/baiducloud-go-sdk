package bls

type ListTaskHostRequest struct {
	TaskID              *string `json:"-"`
	InstanceIDPattern   *string `json:"-"`
	InstanceNamePattern *string `json:"-"`
	InstanceIPPattern   *string `json:"-"`
	StatusPattern       *string `json:"-"`
	GroupID             *string `json:"-"`
	Offset              *int32  `json:"-"`
	Size                *int32  `json:"-"`
	Locale              *string `json:"-"`
}
