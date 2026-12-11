package nds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListRuleGroupsResponse struct {
	bce.BaseResponse
	Result      []*TrafficMirrorRuleGroup `json:"result,omitempty"`
	Marker      *string                   `json:"marker,omitempty"`
	IsTruncated *bool                     `json:"isTruncated,omitempty"`
	NextMarker  *string                   `json:"nextMarker,omitempty"`
	MaxKeys     *int32                    `json:"maxKeys,omitempty"`
}
