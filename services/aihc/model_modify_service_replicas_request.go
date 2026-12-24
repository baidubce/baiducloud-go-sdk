package aihc

type ModifyServiceReplicasRequest struct {
	ServiceId     *string `json:"-"`
	InstanceCount *int32  `json:"-"`
}
