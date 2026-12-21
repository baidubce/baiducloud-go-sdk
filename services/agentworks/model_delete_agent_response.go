package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DeleteAgentResponse struct {
	bce.BaseResponse
	AgentId   *string `json:"agentId,omitempty"`
	AgentName *string `json:"agentName,omitempty"`
}
