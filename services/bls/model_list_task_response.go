package bls

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListTaskResponse struct {
	bce.BaseResponse
	TotalSize *int32        `json:"totalSize,omitempty"`
	Offset    *int32        `json:"offset,omitempty"`
	Size      *int32        `json:"size,omitempty"`
	Tasks     []*TaskStatus `json:"tasks,omitempty"`
}
