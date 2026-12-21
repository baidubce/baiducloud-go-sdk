package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DeleteModelServiceResponse struct {
	bce.BaseResponse
	ServiceId *string `json:"serviceId,omitempty"`
	ModelName *string `json:"modelName,omitempty"`
}
