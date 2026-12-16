package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryTheWhitelistGroupingListResponse struct {
	bce.BaseResponse
	Result             *interface{}   `json:"result,omitempty"`
	ResultGroups       []*interface{} `json:"result.groups,omitempty"`
	ResultGroupsUuid   *string        `json:"result.groups[].uuid,omitempty"`
	ResultGroupsName   *string        `json:"result.groups[].name,omitempty"`
	ResultGroupsStatus *string        `json:"result.groups[].status,omitempty"`
	ResultGroupsIps    []*string      `json:"result.groups[].ips,omitempty"`
}
