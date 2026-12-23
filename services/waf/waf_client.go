package waf

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
	"github.com/baidubce/baiducloud-go-sdk/core/http"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
)

const (
	VERSION_V1 = "v1"
)

// InstanceList
//
// PARAMS:
//   - request: the arguments to InstanceList
//
// RETURNS:
//   - InstanceListResponse: The return type of the InstanceList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) InstanceList(request *InstanceListRequest) (*InstanceListResponse, error) {
	result := &InstanceListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getInstanceListUri(VERSION_V1)).
		WithQueryParamFilter("domain", util.StringValue(request.Domain)).
		WithQueryParamFilter("pageNo", util.StringValue(request.PageNo)).
		WithQueryParamFilter("pageSize", util.StringValue(request.PageSize)).
		WithQueryParamFilter("status", util.Int32Value(request.Status)).
		WithQueryParamFilter("instanceName", util.StringValue(request.InstanceName)).
		WithQueryParamFilter("instanceId", util.StringValue(request.InstanceId)).
		WithQueryParamFilter("wafType", util.StringValue(request.WafType)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}
