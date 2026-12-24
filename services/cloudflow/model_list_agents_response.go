package cloudflow

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListAgentsResponse struct {
	bce.BaseResponse
	Success                 *bool          `json:"success,omitempty"`
	TotalCount              *int32         `json:"totalCount,omitempty"`
	Result                  []*interface{} `json:"result,omitempty"`
	ResultName              *string        `json:"result[].name,omitempty"`
	ResultVersion           *string        `json:"result[].version,omitempty"`
	ResultOnline            *bool          `json:"result[].online,omitempty"`
	ResultLastHeartbeatTime *int32         `json:"result[].lastHeartbeatTime,omitempty"`
	ResultRemoteAddr        *string        `json:"result[].remoteAddr,omitempty"`
	ResultOwnedTaskCount    *int32         `json:"result[].ownedTaskCount,omitempty"`
}
