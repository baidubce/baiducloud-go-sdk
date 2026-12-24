package aihc

type DisableServicePodRequest struct {
	ServiceId  *string `json:"-"`
	InstanceId *string `json:"-"`
	Block      *bool   `json:"-"`
}
