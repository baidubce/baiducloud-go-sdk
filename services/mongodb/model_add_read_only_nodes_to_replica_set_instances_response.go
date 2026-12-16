package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type AddReadOnlyNodesToReplicaSetInstancesResponse struct {
	bce.BaseResponse
	OrderId           *string   `json:"orderId,omitempty"`
	ReadonlyMemberIds []*string `json:"readonlyMemberIds,omitempty"`
}
