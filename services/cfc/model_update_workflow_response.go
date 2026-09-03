package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type UpdateWorkflowResponse struct {
	bce.BaseResponse
	Name        *string `json:"name,omitempty"`
	WorkspaceId *string `json:"workspaceId,omitempty"`
	CfcType     *string `json:"type,omitempty"`
	Definition  *string `json:"definition,omitempty"`
	Description *string `json:"description,omitempty"`
	CreatedAt   *string `json:"created_at,omitempty"`
	UpdatedAt   *string `json:"updated_at,omitempty"`
}
