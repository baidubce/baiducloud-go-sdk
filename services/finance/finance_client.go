package finance

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
	"github.com/baidubce/baiducloud-go-sdk/core/http"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
)

const (
	VERSION_V1 = "v1"
)

// CreateRenewResourceRule
//
// PARAMS:
//   - request: the arguments to CreateRenewResourceRule
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) CreateRenewResourceRule(request *CreateRenewResourceRuleRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateRenewResourceRuleUri(VERSION_V1)).
		WithBody(request).
		Do()
}

// GetRenewResourceList
//
// PARAMS:
//   - request: the arguments to GetRenewResourceList
//
// RETURNS:
//   - GetRenewResourceListResponse: The return type of the GetRenewResourceList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetRenewResourceList(request *GetRenewResourceListRequest) (*GetRenewResourceListResponse, error) {
	result := &GetRenewResourceListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getGetRenewResourceListUri(VERSION_V1)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryChargeItemBill
//
// PARAMS:
//   - request: the arguments to QueryChargeItemBill
//
// RETURNS:
//   - QueryChargeItemBillResponse: The return type of the QueryChargeItemBill interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryChargeItemBill(request *QueryChargeItemBillRequest) (*QueryChargeItemBillResponse, error) {
	result := &QueryChargeItemBillResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getQueryChargeItemBillUri(VERSION_V1)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryCostShareBill
//
// PARAMS:
//   - request: the arguments to QueryCostShareBill
//
// RETURNS:
//   - QueryCostShareBillResponse: The return type of the QueryCostShareBill interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryCostShareBill(request *QueryCostShareBillRequest) (*QueryCostShareBillResponse, error) {
	result := &QueryCostShareBillResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryCostShareBillUri(VERSION_V1)).
		WithQueryParamFilter("month", util.StringValue(request.Month)).
		WithQueryParamFilter("startDay", util.StringValue(request.StartDay)).
		WithQueryParamFilter("endDay", util.StringValue(request.EndDay)).
		WithQueryParamFilter("queryAccountId", util.StringValue(request.QueryAccountId)).
		WithQueryParamFilter("productType", util.StringValue(request.ProductType)).
		WithQueryParamFilter("serviceType", util.StringValue(request.ServiceType)).
		WithQueryParamFilter("showDeductPrice", util.BoolValue(request.ShowDeductPrice)).
		WithQueryParamFilter("showControversial", util.BoolValue(request.ShowControversial)).
		WithQueryParamFilter("displaySystemUnit", util.StringValue(request.DisplaySystemUnit)).
		WithQueryParamFilter("pageNo", util.Int32Value(request.PageNo)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryCostSplitBill
//
// PARAMS:
//   - request: the arguments to QueryCostSplitBill
//
// RETURNS:
//   - QueryCostSplitBillResponse: The return type of the QueryCostSplitBill interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryCostSplitBill(request *QueryCostSplitBillRequest) (*QueryCostSplitBillResponse, error) {
	result := &QueryCostSplitBillResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryCostSplitBillUri(VERSION_V1)).
		WithQueryParamFilter("month", util.StringValue(request.Month)).
		WithQueryParamFilter("startDay", util.StringValue(request.StartDay)).
		WithQueryParamFilter("endDay", util.StringValue(request.EndDay)).
		WithQueryParamFilter("queryAccountId", util.StringValue(request.QueryAccountId)).
		WithQueryParamFilter("productType", util.StringValue(request.ProductType)).
		WithQueryParamFilter("serviceType", util.StringValue(request.ServiceType)).
		WithQueryParamFilter("instanceId", util.StringValue(request.InstanceId)).
		WithQueryParamFilter("pageNo", util.Int32Value(request.PageNo)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryMonthlyProductBill
//
// PARAMS:
//   - request: the arguments to QueryMonthlyProductBill
//
// RETURNS:
//   - QueryMonthlyProductBillResponse: The return type of the QueryMonthlyProductBill interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryMonthlyProductBill(request *QueryMonthlyProductBillRequest) (*QueryMonthlyProductBillResponse, error) {
	result := &QueryMonthlyProductBillResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryMonthlyProductBillUri(VERSION_V1)).
		WithQueryParamFilter("billMonth", util.StringValue(request.BillMonth)).
		WithQueryParamFilter("startDay", util.StringValue(request.StartDay)).
		WithQueryParamFilter("endDay", util.StringValue(request.EndDay)).
		WithQueryParamFilter("serviceType", util.StringValue(request.ServiceType)).
		WithQueryParamFilter("productType", util.StringValue(request.ProductType)).
		WithQueryParamFilter("queryAccountId", util.StringValue(request.QueryAccountId)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryResourceMonthBill
//
// PARAMS:
//   - request: the arguments to QueryResourceMonthBill
//
// RETURNS:
//   - QueryResourceMonthBillResponse: The return type of the QueryResourceMonthBill interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryResourceMonthBill(request *QueryResourceMonthBillRequest) (*QueryResourceMonthBillResponse, error) {
	result := &QueryResourceMonthBillResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryResourceMonthBillUri(VERSION_V1)).
		WithQueryParamFilter("month", util.StringValue(request.Month)).
		WithQueryParamFilter("beginTime", util.StringValue(request.BeginTime)).
		WithQueryParamFilter("endTime", util.StringValue(request.EndTime)).
		WithQueryParamFilter("granularity", util.StringValue(request.Granularity)).
		WithQueryParamFilter("productType", util.StringValue(request.ProductType)).
		WithQueryParamFilter("serviceType", util.StringValue(request.ServiceType)).
		WithQueryParamFilter("instanceId", util.StringValue(request.InstanceId)).
		WithQueryParamFilter("queryAccountId", util.StringValue(request.QueryAccountId)).
		WithQueryParamFilter("showControversial", util.BoolValue(request.ShowControversial)).
		WithQueryParamFilter("displaySystemUnit", util.StringValue(request.DisplaySystemUnit)).
		WithQueryParamFilter("pageNo", util.Int32Value(request.PageNo)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}
