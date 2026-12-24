package waf

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
	"github.com/baidubce/baiducloud-go-sdk/core/http"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
)

const (
	VERSION_V1 = "v1"
)

// CustomRuleList
//
// PARAMS:
//   - request: the arguments to CustomRuleList
//
// RETURNS:
//   - CustomRuleListResponse: The return type of the CustomRuleList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CustomRuleList(request *CustomRuleListRequest) (*CustomRuleListResponse, error) {
	result := &CustomRuleListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCustomRuleListUri(VERSION_V1)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DomainList
//
// PARAMS:
//   - request: the arguments to DomainList
//
// RETURNS:
//   - DomainListResponse: The return type of the DomainList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DomainList(request *DomainListRequest) (*DomainListResponse, error) {
	result := &DomainListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDomainListUri(VERSION_V1)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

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

// WhiteRuleList
//
// PARAMS:
//   - request: the arguments to WhiteRuleList
//
// RETURNS:
//   - WhiteRuleListResponse: The return type of the WhiteRuleList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) WhiteRuleList(request *WhiteRuleListRequest) (*WhiteRuleListResponse, error) {
	result := &WhiteRuleListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getWhiteRuleListUri(VERSION_V1)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}
