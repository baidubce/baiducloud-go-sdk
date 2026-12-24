package aihc

type DeleteServicePodRequest struct {
	ServiceId  *string `json:"-"`
	InstanceId *string `json:"-"`
}
