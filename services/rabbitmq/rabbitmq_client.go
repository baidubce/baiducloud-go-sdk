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

// ExpandBrokerDiskCapacity
//
// PARAMS:
//   - request: the arguments to ExpandBrokerDiskCapacity
//
// RETURNS:
//   - ExpandBrokerDiskCapacityResponse: The return type of the ExpandBrokerDiskCapacity interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ExpandBrokerDiskCapacity(request *ExpandBrokerDiskCapacityRequest) (*ExpandBrokerDiskCapacityResponse, error) {
	result := &ExpandBrokerDiskCapacityResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getExpandBrokerDiskCapacityUri(VERSION_V2, util.StringValue(request.ClusterId))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetAction
//
// PARAMS:
//   - request: the arguments to GetAction
//
// RETURNS:
//   - GetActionResponse: The return type of the GetAction interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetAction(request *GetActionRequest) (*GetActionResponse, error) {
	result := &GetActionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetActionUri(VERSION_V2, util.StringValue(request.ClusterId), util.StringValue(request.ActionId))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetClusterAccessEndpoints
//
// PARAMS:
//   - request: the arguments to GetClusterAccessEndpoints
//
// RETURNS:
//   - GetClusterAccessEndpointsResponse: The return type of the GetClusterAccessEndpoints interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetClusterAccessEndpoints(request *GetClusterAccessEndpointsRequest) (*GetClusterAccessEndpointsResponse, error) {
	result := &GetClusterAccessEndpointsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetClusterAccessEndpointsUri(VERSION_V2, util.StringValue(request.ClusterId))).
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

// GetClusterNodes
//
// PARAMS:
//   - request: the arguments to GetClusterNodes
//
// RETURNS:
//   - GetClusterNodesResponse: The return type of the GetClusterNodes interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetClusterNodes(request *GetClusterNodesRequest) (*GetClusterNodesResponse, error) {
	result := &GetClusterNodesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetClusterNodesUri(VERSION_V2, util.StringValue(request.ClusterId))).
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

// GetOperation
//
// PARAMS:
//   - request: the arguments to GetOperation
//
// RETURNS:
//   - GetOperationResponse: The return type of the GetOperation interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetOperation(request *GetOperationRequest) (*GetOperationResponse, error) {
	result := &GetOperationResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetOperationUri(VERSION_V2, util.StringValue(request.ClusterId), util.StringValue(request.ActionId), util.StringValue(request.OperationId))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// IncreaseBrokerCount
//
// PARAMS:
//   - request: the arguments to IncreaseBrokerCount
//
// RETURNS:
//   - IncreaseBrokerCountResponse: The return type of the IncreaseBrokerCount interface.
//   - error: nil if success otherwise the specific error
func (c *Client) IncreaseBrokerCount(request *IncreaseBrokerCountRequest) (*IncreaseBrokerCountResponse, error) {
	result := &IncreaseBrokerCountResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getIncreaseBrokerCountUri(VERSION_V2, util.StringValue(request.ClusterId))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ListActions
//
// PARAMS:
//   - request: the arguments to ListActions
//
// RETURNS:
//   - ListActionsResponse: The return type of the ListActions interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ListActions(request *ListActionsRequest) (*ListActionsResponse, error) {
	result := &ListActionsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getListActionsUri(VERSION_V2, util.StringValue(request.ClusterId))).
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

// ListClusters
//
// PARAMS:
//   - request: the arguments to ListClusters
//
// RETURNS:
//   - ListClustersResponse: The return type of the ListClusters interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ListClusters(request *ListClustersRequest) (*ListClustersResponse, error) {
	result := &ListClustersResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getListClustersUri(VERSION_V2)).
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

// SwitchClusterPublicAccess
//
// PARAMS:
//   - request: the arguments to SwitchClusterPublicAccess
//
// RETURNS:
//   - SwitchClusterPublicAccessResponse: The return type of the SwitchClusterPublicAccess interface.
//   - error: nil if success otherwise the specific error
func (c *Client) SwitchClusterPublicAccess(request *SwitchClusterPublicAccessRequest) (*SwitchClusterPublicAccessResponse, error) {
	result := &SwitchClusterPublicAccessResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getSwitchClusterPublicAccessUri(VERSION_V2, util.StringValue(request.ClusterId))).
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
