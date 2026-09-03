package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListExecutionsResponse struct {
	bce.BaseResponse
	Executions               []*map[string]string    `json:"executions,omitempty"`
	ExecutionsOutput         *string                 `json:"executions[].output,omitempty"`
	ExecutionsInput          *string                 `json:"executions[].input,omitempty"`
	ExecutionsStartedTime    *map[string]interface{} `json:"executions[].startedTime,omitempty"`
	ExecutionsStoppedTime    *map[string]interface{} `json:"executions[].stoppedTime,omitempty"`
	ExecutionsFlowName       *string                 `json:"executions[].flowName,omitempty"`
	ExecutionsName           *string                 `json:"executions[].name,omitempty"`
	ExecutionsStatus         *string                 `json:"executions[].status,omitempty"`
	ExecutionsFlowDefinition *string                 `json:"executions[].flowDefinition,omitempty"`
	Total                    *map[string]interface{} `json:"total,omitempty"`
}
