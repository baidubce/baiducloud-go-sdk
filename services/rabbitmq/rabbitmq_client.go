package rabbitmq

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
	"github.com/baidubce/baiducloud-go-sdk/core/http"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
)

const (
	VERSION_V2 = "v2"
)

// CreateCluster
//
// PARAMS:
//   - request: the arguments to CreateCluster
//
// RETURNS:
//   - CreateClusterResponse: The return type of the CreateCluster interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateCluster(request *CreateClusterRequest) (*CreateClusterResponse, error) {
	result := &CreateClusterResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateClusterUri(VERSION_V2)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteCluster
//
// PARAMS:
//   - request: the arguments to DeleteCluster
//
// RETURNS:
//   - DeleteClusterResponse: The return type of the DeleteCluster interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteCluster(request *DeleteClusterRequest) (*DeleteClusterResponse, error) {
	result := &DeleteClusterResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteClusterUri(VERSION_V2, util.StringValue(request.ClusterId))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetAccessEndpointsByClusterId
//
// PARAMS:
//   - request: the arguments to GetAccessEndpointsByClusterId
//
// RETURNS:
//   - GetAccessEndpointsByClusterIdResponse: The return type of the GetAccessEndpointsByClusterId interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetAccessEndpointsByClusterId(request *GetAccessEndpointsByClusterIdRequest) (*GetAccessEndpointsByClusterIdResponse, error) {
	result := &GetAccessEndpointsByClusterIdResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetAccessEndpointsByClusterIdUri(VERSION_V2, util.StringValue(request.ClusterId))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetClusterDetail
//
// PARAMS:
//   - request: the arguments to GetClusterDetail
//
// RETURNS:
//   - GetClusterDetailResponse: The return type of the GetClusterDetail interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetClusterDetail(request *GetClusterDetailRequest) (*GetClusterDetailResponse, error) {
	result := &GetClusterDetailResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetClusterDetailUri(VERSION_V2, util.StringValue(request.ClusterId))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetNodesByCluster
//
// PARAMS:
//   - request: the arguments to GetNodesByCluster
//
// RETURNS:
//   - GetNodesByClusterResponse: The return type of the GetNodesByCluster interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetNodesByCluster(request *GetNodesByClusterRequest) (*GetNodesByClusterResponse, error) {
	result := &GetNodesByClusterResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetNodesByClusterUri(VERSION_V2, util.StringValue(request.ClusterId))).
		WithQueryParamFilter("marker", util.StringValue(request.Marker)).
		WithQueryParamFilter("maxKeys", util.Int32Value(request.MaxKeys)).
		WithQueryParamFilter("state", util.StringValue(request.State)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetOperationsDetail
//
// PARAMS:
//   - request: the arguments to GetOperationsDetail
//
// RETURNS:
//   - GetOperationsDetailResponse: The return type of the GetOperationsDetail interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetOperationsDetail(request *GetOperationsDetailRequest) (*GetOperationsDetailResponse, error) {
	result := &GetOperationsDetailResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetOperationsDetailUri(VERSION_V2, util.StringValue(request.ClusterId), util.StringValue(request.ActionId), util.StringValue(request.OperationId))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryClusterList
//
// PARAMS:
//   - request: the arguments to QueryClusterList
//
// RETURNS:
//   - QueryClusterListResponse: The return type of the QueryClusterList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryClusterList(request *QueryClusterListRequest) (*QueryClusterListResponse, error) {
	result := &QueryClusterListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryClusterListUri(VERSION_V2)).
		WithQueryParamFilter("marker", util.StringValue(request.Marker)).
		WithQueryParamFilter("maxKeys", util.Int32Value(request.MaxKeys)).
		WithQueryParamFilter("clusterName", util.StringValue(request.ClusterName)).
		WithQueryParamFilter("state", util.StringValue(request.State)).
		WithQueryParamFilter("mode", util.StringValue(request.Mode)).
		WithQueryParamFilter("rabbitmqVersion", util.StringValue(request.RabbitmqVersion)).
		WithQueryParamFilter("payment", util.StringValue(request.Payment)).
		WithQueryParamFilter("tagKey", util.StringValue(request.TagKey)).
		WithQueryParamFilter("tagValue", util.StringValue(request.TagValue)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryTaskDetail
//
// PARAMS:
//   - request: the arguments to QueryTaskDetail
//
// RETURNS:
//   - QueryTaskDetailResponse: The return type of the QueryTaskDetail interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryTaskDetail(request *QueryTaskDetailRequest) (*QueryTaskDetailResponse, error) {
	result := &QueryTaskDetailResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryTaskDetailUri(VERSION_V2, util.StringValue(request.ClusterId), util.StringValue(request.ActionId))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryTaskList
//
// PARAMS:
//   - request: the arguments to QueryTaskList
//
// RETURNS:
//   - QueryTaskListResponse: The return type of the QueryTaskList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryTaskList(request *QueryTaskListRequest) (*QueryTaskListResponse, error) {
	result := &QueryTaskListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryTaskListUri(VERSION_V2, util.StringValue(request.ClusterId))).
		WithQueryParamFilter("marker", util.StringValue(request.Marker)).
		WithQueryParamFilter("maxKeys", util.Int32Value(request.MaxKeys)).
		WithQueryParamFilter("name", util.StringValue(request.Name)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// StartCluster
//
// PARAMS:
//   - request: the arguments to StartCluster
//
// RETURNS:
//   - StartClusterResponse: The return type of the StartCluster interface.
//   - error: nil if success otherwise the specific error
func (c *Client) StartCluster(request *StartClusterRequest) (*StartClusterResponse, error) {
	result := &StartClusterResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getStartClusterUri(VERSION_V2, util.StringValue(request.ClusterId))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// StopCluster
//
// PARAMS:
//   - request: the arguments to StopCluster
//
// RETURNS:
//   - StopClusterResponse: The return type of the StopCluster interface.
//   - error: nil if success otherwise the specific error
func (c *Client) StopCluster(request *StopClusterRequest) (*StopClusterResponse, error) {
	result := &StopClusterResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getStopClusterUri(VERSION_V2, util.StringValue(request.ClusterId))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// SwitchEip
//
// PARAMS:
//   - request: the arguments to SwitchEip
//
// RETURNS:
//   - SwitchEipResponse: The return type of the SwitchEip interface.
//   - error: nil if success otherwise the specific error
func (c *Client) SwitchEip(request *SwitchEipRequest) (*SwitchEipResponse, error) {
	result := &SwitchEipResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getSwitchEipUri(VERSION_V2, util.StringValue(request.ClusterId))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateBrokerCount
//
// PARAMS:
//   - request: the arguments to UpdateBrokerCount
//
// RETURNS:
//   - UpdateBrokerCountResponse: The return type of the UpdateBrokerCount interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateBrokerCount(request *UpdateBrokerCountRequest) (*UpdateBrokerCountResponse, error) {
	result := &UpdateBrokerCountResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateBrokerCountUri(VERSION_V2, util.StringValue(request.ClusterId))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateBrokerNodeType
//
// PARAMS:
//   - request: the arguments to UpdateBrokerNodeType
//
// RETURNS:
//   - UpdateBrokerNodeTypeResponse: The return type of the UpdateBrokerNodeType interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateBrokerNodeType(request *UpdateBrokerNodeTypeRequest) (*UpdateBrokerNodeTypeResponse, error) {
	result := &UpdateBrokerNodeTypeResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateBrokerNodeTypeUri(VERSION_V2, util.StringValue(request.ClusterId))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateSecurityGroups
//
// PARAMS:
//   - request: the arguments to UpdateSecurityGroups
//
// RETURNS:
//   - UpdateSecurityGroupsResponse: The return type of the UpdateSecurityGroups interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateSecurityGroups(request *UpdateSecurityGroupsRequest) (*UpdateSecurityGroupsResponse, error) {
	result := &UpdateSecurityGroupsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateSecurityGroupsUri(VERSION_V2, util.StringValue(request.ClusterId))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdatebrokerDiskCapacity
//
// PARAMS:
//   - request: the arguments to UpdatebrokerDiskCapacity
//
// RETURNS:
//   - UpdatebrokerDiskCapacityResponse: The return type of the UpdatebrokerDiskCapacity interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdatebrokerDiskCapacity(request *UpdatebrokerDiskCapacityRequest) (*UpdatebrokerDiskCapacityResponse, error) {
	result := &UpdatebrokerDiskCapacityResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdatebrokerDiskCapacityUri(VERSION_V2, util.StringValue(request.ClusterId))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}
