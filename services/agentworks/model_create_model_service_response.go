package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateModelServiceResponse struct {
	bce.BaseResponse
	ServiceId *string `json:"serviceId,omitempty"`
	ModelName *string `json:"modelName,omitempty"`
	Source    *string `json:"source,omitempty"`
}
