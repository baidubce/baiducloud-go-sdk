package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeTrajectoriesResponse struct {
	bce.BaseResponse
	Success      *bool             `json:"success,omitempty"`
	Code         *string           `json:"code,omitempty"`
	Message      *string           `json:"message,omitempty"`
	RequestId    *string           `json:"requestId,omitempty"`
	Trajectories []*TrajectoryView `json:"trajectories,omitempty"`
	NextMarker   *string           `json:"nextMarker,omitempty"`
	IsTruncated  *bool             `json:"isTruncated,omitempty"`
}
