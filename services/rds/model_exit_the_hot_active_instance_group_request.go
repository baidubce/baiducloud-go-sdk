package rds

type ExitTheHotActiveInstanceGroupRequest struct {
	GroupId    *string `json:"-"`
	InstanceId *string `json:"-"`
}
