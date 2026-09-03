package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type WorkflowListListflowResponse struct {
	bce.BaseResponse
	Flows                 []*map[string]string `json:"flows,omitempty"`
	FlowsCreatedTime      *string              `json:"flows[].createdTime,omitempty"`
	FlowsDefinition       *string              `json:"flows[].definition,omitempty"`
	FlowsDescription      *string              `json:"flows[].description,omitempty"`
	FlowsLastModifiedTime *string              `json:"flows[].lastModifiedTime,omitempty"`
	FlowsName             *string              `json:"flows[].name,omitempty"`
	FlowsType             *string              `json:"flows[].type,omitempty"`
}
