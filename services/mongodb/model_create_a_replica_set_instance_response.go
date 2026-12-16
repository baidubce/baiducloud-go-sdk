package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateAReplicaSetInstanceResponse struct {
	bce.BaseResponse
	DbInstanceSimpleModels *DbInstanceSimpleModel `json:"dbInstanceSimpleModels,omitempty"`
}
