package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type UpdateClusterDiskEncrypResponse struct {
	bce.BaseResponse
	Success    *bool   `json:"success,omitempty"`
	WorkflowID *string `json:"workflowID,omitempty"`
}
