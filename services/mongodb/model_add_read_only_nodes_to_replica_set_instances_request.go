package mongodb

type AddReadOnlyNodesToReplicaSetInstancesRequest struct {
	DbInstanceId    *string      `json:"-"`
	ClientToken     *string      `json:"-"`
	ReadonlyNodeNum *int32       `json:"readonlyNodeNum,omitempty"`
	Subnet          *SubnetModel `json:"subnet,omitempty"`
}
