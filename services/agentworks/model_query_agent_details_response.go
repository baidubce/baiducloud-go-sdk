package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryAgentDetailsResponse struct {
	bce.BaseResponse
	AgentId     *string   `json:"agentId,omitempty"`
	AgentName   *string   `json:"agentName,omitempty"`
	Description *string   `json:"description,omitempty"`
	Version     *int64    `json:"version,omitempty"`
	HarnessType *string   `json:"harnessType,omitempty"`
	CreateTime  *string   `json:"createTime,omitempty"`
	UpdateTime  *string   `json:"updateTime,omitempty"`
	Status      *string   `json:"status,omitempty"`
	Def         *AgentDef `json:"def,omitempty"`
}
