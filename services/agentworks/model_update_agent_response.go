package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type UpdateAgentResponse struct {
	bce.BaseResponse
	AgentId     *string `json:"agentId,omitempty"`
	AgentName   *string `json:"agentName,omitempty"`
	Version     *int64  `json:"version,omitempty"`
	HarnessType *string `json:"harnessType,omitempty"`
	Status      *string `json:"status,omitempty"`
}
