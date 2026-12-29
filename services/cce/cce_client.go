package cce

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
	"github.com/baidubce/baiducloud-go-sdk/core/http"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
)

const ()

// BatchCreateDiagnosisTasks
//
// PARAMS:
//   - request: the arguments to BatchCreateDiagnosisTasks
//
// RETURNS:
//   - BatchCreateDiagnosisTasksResponse: The return type of the BatchCreateDiagnosisTasks interface.
//   - error: nil if success otherwise the specific error
func (c *Client) BatchCreateDiagnosisTasks(request *BatchCreateDiagnosisTasksRequest) (*BatchCreateDiagnosisTasksResponse, error) {
	result := &BatchCreateDiagnosisTasksResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getBatchCreateDiagnosisTasksUri(util.StringValue(request.ClusterID))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CheckAuxiliaryIPCIDR
//
// PARAMS:
//   - request: the arguments to CheckAuxiliaryIPCIDR
//
// RETURNS:
//   - CheckAuxiliaryIPCIDRResponse: The return type of the CheckAuxiliaryIPCIDR interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CheckAuxiliaryIPCIDR(request *CheckAuxiliaryIPCIDRRequest) (*CheckAuxiliaryIPCIDRResponse, error) {
	result := &CheckAuxiliaryIPCIDRResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCheckAuxiliaryIPCIDRUri()).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CheckClusterIPCIDR
//
// PARAMS:
//   - request: the arguments to CheckClusterIPCIDR
//
// RETURNS:
//   - CheckClusterIPCIDRResponse: The return type of the CheckClusterIPCIDR interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CheckClusterIPCIDR(request *CheckClusterIPCIDRRequest) (*CheckClusterIPCIDRResponse, error) {
	result := &CheckClusterIPCIDRResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCheckClusterIPCIDRUri()).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CheckContainerNetworkCIDR
//
// PARAMS:
//   - request: the arguments to CheckContainerNetworkCIDR
//
// RETURNS:
//   - CheckContainerNetworkCIDRResponse: The return type of the CheckContainerNetworkCIDR interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CheckContainerNetworkCIDR(request *CheckContainerNetworkCIDRRequest) (*CheckContainerNetworkCIDRResponse, error) {
	result := &CheckContainerNetworkCIDRResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCheckContainerNetworkCIDRUri()).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateAClusterV2
//
// PARAMS:
//   - request: the arguments to CreateAClusterV2
//
// RETURNS:
//   - CreateAClusterV2Response: The return type of the CreateAClusterV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateAClusterV2(request *CreateAClusterV2Request) (*CreateAClusterV2Response, error) {
	result := &CreateAClusterV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateAClusterV2Uri()).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateAShrinkingNodeGroupTaskV2
//
// PARAMS:
//   - request: the arguments to CreateAShrinkingNodeGroupTaskV2
//
// RETURNS:
//   - CreateAShrinkingNodeGroupTaskV2Response: The return type of the CreateAShrinkingNodeGroupTaskV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateAShrinkingNodeGroupTaskV2(request *CreateAShrinkingNodeGroupTaskV2Request) (*CreateAShrinkingNodeGroupTaskV2Response, error) {
	result := &CreateAShrinkingNodeGroupTaskV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getCreateAShrinkingNodeGroupTaskV2Uri(util.StringValue(request.ClusterID), util.StringValue(request.InstanceGroupID))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateAnAutoscalerV2
//
// PARAMS:
//   - request: the arguments to CreateAnAutoscalerV2
//
// RETURNS:
//   - CreateAnAutoscalerV2Response: The return type of the CreateAnAutoscalerV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateAnAutoscalerV2(request *CreateAnAutoscalerV2Request) (*CreateAnAutoscalerV2Response, error) {
	result := &CreateAnAutoscalerV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateAnAutoscalerV2Uri(util.StringValue(request.ClusterID))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateDiagnosisTask
//
// PARAMS:
//   - request: the arguments to CreateDiagnosisTask
//
// RETURNS:
//   - CreateDiagnosisTaskResponse: The return type of the CreateDiagnosisTask interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateDiagnosisTask(request *CreateDiagnosisTaskRequest) (*CreateDiagnosisTaskResponse, error) {
	result := &CreateDiagnosisTaskResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateDiagnosisTaskUri(util.StringValue(request.ClusterID))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateExpansionNodeGroupTaskV2
//
// PARAMS:
//   - request: the arguments to CreateExpansionNodeGroupTaskV2
//
// RETURNS:
//   - CreateExpansionNodeGroupTaskV2Response: The return type of the CreateExpansionNodeGroupTaskV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateExpansionNodeGroupTaskV2(request *CreateExpansionNodeGroupTaskV2Request) (*CreateExpansionNodeGroupTaskV2Response, error) {
	result := &CreateExpansionNodeGroupTaskV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getCreateExpansionNodeGroupTaskV2Uri(util.StringValue(request.ClusterID), util.StringValue(request.InstanceGroupID))).
		WithQueryParamFilter("upToReplicas", util.Int32Value(request.UpToReplicas)).
		WithQueryParamFilter("upReplicas", util.Int32Value(request.UpReplicas)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateInspection
//
// PARAMS:
//   - request: the arguments to CreateInspection
//
// RETURNS:
//   - CreateInspectionResponse: The return type of the CreateInspection interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateInspection(request *CreateInspectionRequest) (*CreateInspectionResponse, error) {
	result := &CreateInspectionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateInspectionUri(util.StringValue(request.ClusterID))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateNodeGroupV2
//
// PARAMS:
//   - request: the arguments to CreateNodeGroupV2
//
// RETURNS:
//   - CreateNodeGroupV2Response: The return type of the CreateNodeGroupV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateNodeGroupV2(request *CreateNodeGroupV2Request) (*CreateNodeGroupV2Response, error) {
	result := &CreateNodeGroupV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateNodeGroupV2Uri(util.StringValue(request.ClusterID))).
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
		WithURL(getDeleteClusterUri(util.StringValue(request.ClusterID))).
		WithQueryParamFilter("deleteResource", util.BoolValue(request.DeleteResource)).
		WithQueryParamFilter("deleteCDSSnapshot", util.BoolValue(request.DeleteCDSSnapshot)).
		WithQueryParamFilter("moveOut", util.BoolValue(request.MoveOut)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteNodeGroupV2
//
// PARAMS:
//   - request: the arguments to DeleteNodeGroupV2
//
// RETURNS:
//   - DeleteNodeGroupV2Response: The return type of the DeleteNodeGroupV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteNodeGroupV2(request *DeleteNodeGroupV2Request) (*DeleteNodeGroupV2Response, error) {
	result := &DeleteNodeGroupV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteNodeGroupV2Uri(util.StringValue(request.ClusterID), util.StringValue(request.InstanceGroupID))).
		WithQueryParamFilter("deleteInstances", util.BoolValue(request.DeleteInstances)).
		WithQueryParamFilter("releaseAllResource", util.BoolValue(request.ReleaseAllResource)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteNodesClusterScalingV2
//
// PARAMS:
//   - request: the arguments to DeleteNodesClusterScalingV2
//
// RETURNS:
//   - DeleteNodesClusterScalingV2Response: The return type of the DeleteNodesClusterScalingV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteNodesClusterScalingV2(request *DeleteNodesClusterScalingV2Request) (*DeleteNodesClusterScalingV2Response, error) {
	result := &DeleteNodesClusterScalingV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getDeleteNodesClusterScalingV2Uri(util.StringValue(request.ClusterID))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetAdminKubeconfig
//
// PARAMS:
//   - request: the arguments to GetAdminKubeconfig
//
// RETURNS:
//   - GetAdminKubeconfigResponse: The return type of the GetAdminKubeconfig interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetAdminKubeconfig(request *GetAdminKubeconfigRequest) (*GetAdminKubeconfigResponse, error) {
	result := &GetAdminKubeconfigResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetAdminKubeconfigUri(util.StringValue(request.ClusterID), util.StringValue(request.Type))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetCluster
//
// PARAMS:
//   - request: the arguments to GetCluster
//
// RETURNS:
//   - GetClusterResponse: The return type of the GetCluster interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetCluster(request *GetClusterRequest) (*GetClusterResponse, error) {
	result := &GetClusterResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetClusterUri(util.StringValue(request.ClusterID))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetClusterEventSteps
//
// PARAMS:
//   - request: the arguments to GetClusterEventSteps
//
// RETURNS:
//   - GetClusterEventStepsResponse: The return type of the GetClusterEventSteps interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetClusterEventSteps(request *GetClusterEventStepsRequest) (*GetClusterEventStepsResponse, error) {
	result := &GetClusterEventStepsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetClusterEventStepsUri(util.StringValue(request.ClusterID))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetComponentStatusV2
//
// PARAMS:
//   - request: the arguments to GetComponentStatusV2
//
// RETURNS:
//   - GetComponentStatusV2Response: The return type of the GetComponentStatusV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetComponentStatusV2(request *GetComponentStatusV2Request) (*GetComponentStatusV2Response, error) {
	result := &GetComponentStatusV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetComponentStatusV2Uri(util.StringValue(request.ClusterID))).
		WithQueryParamFilter("addons", util.StringValue(request.Addons)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetDiagnosisReportDetail
//
// PARAMS:
//   - request: the arguments to GetDiagnosisReportDetail
//
// RETURNS:
//   - GetDiagnosisReportDetailResponse: The return type of the GetDiagnosisReportDetail interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetDiagnosisReportDetail(request *GetDiagnosisReportDetailRequest) (*GetDiagnosisReportDetailResponse, error) {
	result := &GetDiagnosisReportDetailResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetDiagnosisReportDetailUri(util.StringValue(request.ClusterID), util.StringValue(request.TaskID))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetInspectionItems
//
// PARAMS:
//   - request: the arguments to GetInspectionItems
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) GetInspectionItems(request *GetInspectionItemsRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetInspectionItemsUri(util.StringValue(request.ClusterID))).
		Do()
}

// GetInspectionSubscriptionConfig
//
// PARAMS:
//   - request: the arguments to GetInspectionSubscriptionConfig
//
// RETURNS:
//   - GetInspectionSubscriptionConfigResponse: The return type of the GetInspectionSubscriptionConfig interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetInspectionSubscriptionConfig(request *GetInspectionSubscriptionConfigRequest) (*GetInspectionSubscriptionConfigResponse, error) {
	result := &GetInspectionSubscriptionConfigResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetInspectionSubscriptionConfigUri(util.StringValue(request.ClusterID))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetLatestReport
//
// PARAMS:
//   - request: the arguments to GetLatestReport
//
// RETURNS:
//   - GetLatestReportResponse: The return type of the GetLatestReport interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetLatestReport(request *GetLatestReportRequest) (*GetLatestReportResponse, error) {
	result := &GetLatestReportResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetLatestReportUri(util.StringValue(request.ClusterID))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetNodeDetailsV2
//
// PARAMS:
//   - request: the arguments to GetNodeDetailsV2
//
// RETURNS:
//   - GetNodeDetailsV2Response: The return type of the GetNodeDetailsV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetNodeDetailsV2(request *GetNodeDetailsV2Request) (*GetNodeDetailsV2Response, error) {
	result := &GetNodeDetailsV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetNodeDetailsV2Uri(util.StringValue(request.ClusterID), util.StringValue(request.InstanceID))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetNodeGroupDetailsV2
//
// PARAMS:
//   - request: the arguments to GetNodeGroupDetailsV2
//
// RETURNS:
//   - GetNodeGroupDetailsV2Response: The return type of the GetNodeGroupDetailsV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetNodeGroupDetailsV2(request *GetNodeGroupDetailsV2Request) (*GetNodeGroupDetailsV2Response, error) {
	result := &GetNodeGroupDetailsV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetNodeGroupDetailsV2Uri(util.StringValue(request.ClusterID), util.StringValue(request.InstanceGroupID))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetPackageListV2
//
// PARAMS:
//   - request: the arguments to GetPackageListV2
//
// RETURNS:
//   - GetPackageListV2Response: The return type of the GetPackageListV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetPackageListV2(request *GetPackageListV2Request) (*GetPackageListV2Response, error) {
	result := &GetPackageListV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getGetPackageListV2Uri()).
		WithQueryParamFilter("type", util.StringValue(request.Type)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetReportByTaskID
//
// PARAMS:
//   - request: the arguments to GetReportByTaskID
//
// RETURNS:
//   - GetReportByTaskIDResponse: The return type of the GetReportByTaskID interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetReportByTaskID(request *GetReportByTaskIDRequest) (*GetReportByTaskIDResponse, error) {
	result := &GetReportByTaskIDResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetReportByTaskIDUri(util.StringValue(request.ClusterID), util.StringValue(request.TaskID))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetReportConfig
//
// PARAMS:
//   - request: the arguments to GetReportConfig
//
// RETURNS:
//   - GetReportConfigResponse: The return type of the GetReportConfig interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetReportConfig(request *GetReportConfigRequest) (*GetReportConfigResponse, error) {
	result := &GetReportConfigResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetReportConfigUri(util.StringValue(request.ClusterID))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetReportList
//
// PARAMS:
//   - request: the arguments to GetReportList
//
// RETURNS:
//   - GetReportListResponse: The return type of the GetReportList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetReportList(request *GetReportListRequest) (*GetReportListResponse, error) {
	result := &GetReportListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetReportListUri(util.StringValue(request.ClusterID))).
		WithQueryParamFilter("pageNo", util.Int32Value(request.PageNo)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithQueryParamFilter("order", util.StringValue(request.Order)).
		WithQueryParamFilter("orderBy", util.StringValue(request.OrderBy)).
		WithQueryParamFilter("inspectionType", util.StringValue(request.InspectionType)).
		WithQueryParamFilter("inspectionStatus", util.StringValue(request.InspectionStatus)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetTaskListV2
//
// PARAMS:
//   - request: the arguments to GetTaskListV2
//
// RETURNS:
//   - GetTaskListV2Response: The return type of the GetTaskListV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetTaskListV2(request *GetTaskListV2Request) (*GetTaskListV2Response, error) {
	result := &GetTaskListV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetTaskListV2Uri(util.StringValue(request.TaskType))).
		WithQueryParamFilter("targetID", util.StringValue(request.TargetID)).
		WithQueryParamFilter("operationType", util.StringValue(request.OperationType)).
		WithQueryParamFilter("phase", util.StringValue(request.Phase)).
		WithQueryParamFilter("order", util.StringValue(request.Order)).
		WithQueryParamFilter("orderBy", util.StringValue(request.OrderBy)).
		WithQueryParamFilter("pageNo", util.Int32Value(request.PageNo)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetTheListOfClusterNodeGroupsV2
//
// PARAMS:
//   - request: the arguments to GetTheListOfClusterNodeGroupsV2
//
// RETURNS:
//   - GetTheListOfClusterNodeGroupsV2Response: The return type of the GetTheListOfClusterNodeGroupsV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetTheListOfClusterNodeGroupsV2(request *GetTheListOfClusterNodeGroupsV2Request) (*GetTheListOfClusterNodeGroupsV2Response, error) {
	result := &GetTheListOfClusterNodeGroupsV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetTheListOfClusterNodeGroupsV2Uri(util.StringValue(request.ClusterID))).
		WithQueryParamFilter("pageNo", util.Int32Value(request.PageNo)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithQueryParamFilter("keywordType", util.StringValue(request.KeywordType)).
		WithQueryParamFilter("keyword", util.StringValue(request.Keyword)).
		WithQueryParamFilter("autoscalerEnabled", util.StringValue(request.AutoscalerEnabled)).
		WithQueryParamFilter("chargingType", util.StringValue(request.ChargingType)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetTheListOfClusterNodesV2
//
// PARAMS:
//   - request: the arguments to GetTheListOfClusterNodesV2
//
// RETURNS:
//   - GetTheListOfClusterNodesV2Response: The return type of the GetTheListOfClusterNodesV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetTheListOfClusterNodesV2(request *GetTheListOfClusterNodesV2Request) (*GetTheListOfClusterNodesV2Response, error) {
	result := &GetTheListOfClusterNodesV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetTheListOfClusterNodesV2Uri(util.StringValue(request.ClusterID))).
		WithQueryParamFilter("keywordType", util.StringValue(request.KeywordType)).
		WithQueryParamFilter("keyword", util.StringValue(request.Keyword)).
		WithQueryParamFilter("orderBy", util.StringValue(request.OrderBy)).
		WithQueryParamFilter("order", util.StringValue(request.Order)).
		WithQueryParamFilter("pageNo", util.Int32Value(request.PageNo)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// HasInspectingTask
//
// PARAMS:
//   - request: the arguments to HasInspectingTask
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) HasInspectingTask(request *HasInspectingTaskRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getHasInspectingTaskUri(util.StringValue(request.ClusterID))).
		Do()
}

// InstallAddon
//
// PARAMS:
//   - request: the arguments to InstallAddon
//
// RETURNS:
//   - InstallAddonResponse: The return type of the InstallAddon interface.
//   - error: nil if success otherwise the specific error
func (c *Client) InstallAddon(request *InstallAddonRequest) (*InstallAddonResponse, error) {
	result := &InstallAddonResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getInstallAddonUri(util.StringValue(request.ClusterID))).
		WithBody(request).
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
		WithURL(getListClustersUri()).
		WithQueryParamFilter("keywordType", util.StringValue(request.KeywordType)).
		WithQueryParamFilter("keyword", util.StringValue(request.Keyword)).
		WithQueryParamFilter("orderBy", util.StringValue(request.OrderBy)).
		WithQueryParamFilter("order", util.StringValue(request.Order)).
		WithQueryParamFilter("pageNo", util.Int32Value(request.PageNo)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ListDiagnosisReports
//
// PARAMS:
//   - request: the arguments to ListDiagnosisReports
//
// RETURNS:
//   - ListDiagnosisReportsResponse: The return type of the ListDiagnosisReports interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ListDiagnosisReports(request *ListDiagnosisReportsRequest) (*ListDiagnosisReportsResponse, error) {
	result := &ListDiagnosisReportsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getListDiagnosisReportsUri(util.StringValue(request.ClusterID))).
		WithQueryParamFilter("type", util.StringValue(request.Type)).
		WithQueryParamFilter("pageNo", util.Int32Value(request.PageNo)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithQueryParamFilter("order", util.StringValue(request.Order)).
		WithQueryParamFilter("orderBy", util.StringValue(request.OrderBy)).
		WithQueryParamFilter("resultFilter", util.StringValue(request.ResultFilter)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ModifyIGAutoScaler
//
// PARAMS:
//   - request: the arguments to ModifyIGAutoScaler
//
// RETURNS:
//   - ModifyIGAutoScalerResponse: The return type of the ModifyIGAutoScaler interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ModifyIGAutoScaler(request *ModifyIGAutoScalerRequest) (*ModifyIGAutoScalerResponse, error) {
	result := &ModifyIGAutoScalerResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getModifyIGAutoScalerUri(util.StringValue(request.ClusterID), util.StringValue(request.InstanceGroupID))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ModifyNodeGroupNodeShrinkProtectionStatusV2
//
// PARAMS:
//   - request: the arguments to ModifyNodeGroupNodeShrinkProtectionStatusV2
//
// RETURNS:
//   - ModifyNodeGroupNodeShrinkProtectionStatusV2Response: The return type of the ModifyNodeGroupNodeShrinkProtectionStatusV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ModifyNodeGroupNodeShrinkProtectionStatusV2(request *ModifyNodeGroupNodeShrinkProtectionStatusV2Request) (*ModifyNodeGroupNodeShrinkProtectionStatusV2Response, error) {
	result := &ModifyNodeGroupNodeShrinkProtectionStatusV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getModifyNodeGroupNodeShrinkProtectionStatusV2Uri(util.StringValue(request.ClusterID))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ModifyTheNumberOfNodeReplicasInANodeGroupV2
//
// PARAMS:
//   - request: the arguments to ModifyTheNumberOfNodeReplicasInANodeGroupV2
//
// RETURNS:
//   - ModifyTheNumberOfNodeReplicasInANodeGroupV2Response: The return type of the ModifyTheNumberOfNodeReplicasInANodeGroupV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ModifyTheNumberOfNodeReplicasInANodeGroupV2(request *ModifyTheNumberOfNodeReplicasInANodeGroupV2Request) (*ModifyTheNumberOfNodeReplicasInANodeGroupV2Response, error) {
	result := &ModifyTheNumberOfNodeReplicasInANodeGroupV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getModifyTheNumberOfNodeReplicasInANodeGroupV2Uri(util.StringValue(request.ClusterID), util.StringValue(request.InstanceGroupID))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// MoveIntoAnExistingNodeV2
//
// PARAMS:
//   - request: the arguments to MoveIntoAnExistingNodeV2
//
// RETURNS:
//   - MoveIntoAnExistingNodeV2Response: The return type of the MoveIntoAnExistingNodeV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) MoveIntoAnExistingNodeV2(request *MoveIntoAnExistingNodeV2Request) (*MoveIntoAnExistingNodeV2Response, error) {
	result := &MoveIntoAnExistingNodeV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getMoveIntoAnExistingNodeV2Uri(util.StringValue(request.ClusterID), util.StringValue(request.InstanceGroupID))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryTheConfigurationOfAutoscalerV2
//
// PARAMS:
//   - request: the arguments to QueryTheConfigurationOfAutoscalerV2
//
// RETURNS:
//   - QueryTheConfigurationOfAutoscalerV2Response: The return type of the QueryTheConfigurationOfAutoscalerV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryTheConfigurationOfAutoscalerV2(request *QueryTheConfigurationOfAutoscalerV2Request) (*QueryTheConfigurationOfAutoscalerV2Response, error) {
	result := &QueryTheConfigurationOfAutoscalerV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryTheConfigurationOfAutoscalerV2Uri(util.StringValue(request.ClusterID))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// RecommendClusterIPCIDR
//
// PARAMS:
//   - request: the arguments to RecommendClusterIPCIDR
//
// RETURNS:
//   - RecommendClusterIPCIDRResponse: The return type of the RecommendClusterIPCIDR interface.
//   - error: nil if success otherwise the specific error
func (c *Client) RecommendClusterIPCIDR(request *RecommendClusterIPCIDRRequest) (*RecommendClusterIPCIDRResponse, error) {
	result := &RecommendClusterIPCIDRResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getRecommendClusterIPCIDRUri()).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// RecommendContainerCIDR
//
// PARAMS:
//   - request: the arguments to RecommendContainerCIDR
//
// RETURNS:
//   - RecommendContainerCIDRResponse: The return type of the RecommendContainerCIDR interface.
//   - error: nil if success otherwise the specific error
func (c *Client) RecommendContainerCIDR(request *RecommendContainerCIDRRequest) (*RecommendContainerCIDRResponse, error) {
	result := &RecommendContainerCIDRResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getRecommendContainerCIDRUri()).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// RetrieveTheNodeGroupNodeListV2
//
// PARAMS:
//   - request: the arguments to RetrieveTheNodeGroupNodeListV2
//
// RETURNS:
//   - RetrieveTheNodeGroupNodeListV2Response: The return type of the RetrieveTheNodeGroupNodeListV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) RetrieveTheNodeGroupNodeListV2(request *RetrieveTheNodeGroupNodeListV2Request) (*RetrieveTheNodeGroupNodeListV2Response, error) {
	result := &RetrieveTheNodeGroupNodeListV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getRetrieveTheNodeGroupNodeListV2Uri(util.StringValue(request.ClusterID), util.StringValue(request.InstanceGroupID))).
		WithQueryParamFilter("pageNo", util.Int32Value(request.PageNo)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// StepsToObtainNodeEventsV2
//
// PARAMS:
//   - request: the arguments to StepsToObtainNodeEventsV2
//
// RETURNS:
//   - StepsToObtainNodeEventsV2Response: The return type of the StepsToObtainNodeEventsV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) StepsToObtainNodeEventsV2(request *StepsToObtainNodeEventsV2Request) (*StepsToObtainNodeEventsV2Response, error) {
	result := &StepsToObtainNodeEventsV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getStepsToObtainNodeEventsV2Uri(util.StringValue(request.InstanceID))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// SynchronizeNodeMetadataV2
//
// PARAMS:
//   - request: the arguments to SynchronizeNodeMetadataV2
//
// RETURNS:
//   - SynchronizeNodeMetadataV2Response: The return type of the SynchronizeNodeMetadataV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) SynchronizeNodeMetadataV2(request *SynchronizeNodeMetadataV2Request) (*SynchronizeNodeMetadataV2Response, error) {
	result := &SynchronizeNodeMetadataV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getSynchronizeNodeMetadataV2Uri(util.StringValue(request.ClusterID))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UnInstallAddon
//
// PARAMS:
//   - request: the arguments to UnInstallAddon
//
// RETURNS:
//   - UnInstallAddonResponse: The return type of the UnInstallAddon interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UnInstallAddon(request *UnInstallAddonRequest) (*UnInstallAddonResponse, error) {
	result := &UnInstallAddonResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getUnInstallAddonUri(util.StringValue(request.ClusterID))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateAddon
//
// PARAMS:
//   - request: the arguments to UpdateAddon
//
// RETURNS:
//   - UpdateAddonResponse: The return type of the UpdateAddon interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateAddon(request *UpdateAddonRequest) (*UpdateAddonResponse, error) {
	result := &UpdateAddonResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateAddonUri(util.StringValue(request.ClusterID))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateAutoscalerConfigurationV2
//
// PARAMS:
//   - request: the arguments to UpdateAutoscalerConfigurationV2
//
// RETURNS:
//   - UpdateAutoscalerConfigurationV2Response: The return type of the UpdateAutoscalerConfigurationV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateAutoscalerConfigurationV2(request *UpdateAutoscalerConfigurationV2Request) (*UpdateAutoscalerConfigurationV2Response, error) {
	result := &UpdateAutoscalerConfigurationV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateAutoscalerConfigurationV2Uri(util.StringValue(request.ClusterID))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateClusterCert
//
// PARAMS:
//   - request: the arguments to UpdateClusterCert
//
// RETURNS:
//   - UpdateClusterCertResponse: The return type of the UpdateClusterCert interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateClusterCert(request *UpdateClusterCertRequest) (*UpdateClusterCertResponse, error) {
	result := &UpdateClusterCertResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateClusterCertUri(util.StringValue(request.ClusterID))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateClusterDeleteProtec
//
// PARAMS:
//   - request: the arguments to UpdateClusterDeleteProtec
//
// RETURNS:
//   - UpdateClusterDeleteProtecResponse: The return type of the UpdateClusterDeleteProtec interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateClusterDeleteProtec(request *UpdateClusterDeleteProtecRequest) (*UpdateClusterDeleteProtecResponse, error) {
	result := &UpdateClusterDeleteProtecResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateClusterDeleteProtecUri(util.StringValue(request.ClusterID))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateClusterDiskEncryp
//
// PARAMS:
//   - request: the arguments to UpdateClusterDiskEncryp
//
// RETURNS:
//   - UpdateClusterDiskEncrypResponse: The return type of the UpdateClusterDiskEncryp interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateClusterDiskEncryp(request *UpdateClusterDiskEncrypRequest) (*UpdateClusterDiskEncrypResponse, error) {
	result := &UpdateClusterDiskEncrypResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateClusterDiskEncrypUri(util.StringValue(request.ClusterID))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateInspectionItems
//
// PARAMS:
//   - request: the arguments to UpdateInspectionItems
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) UpdateInspectionItems(request *UpdateInspectionItemsRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateInspectionItemsUri(util.StringValue(request.ClusterID))).
		Do()
}

// UpdateInspectionSubscriptionConfig
//
// PARAMS:
//   - request: the arguments to UpdateInspectionSubscriptionConfig
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) UpdateInspectionSubscriptionConfig(request *UpdateInspectionSubscriptionConfigRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateInspectionSubscriptionConfigUri(util.StringValue(request.ClusterID))).
		WithBody(request).
		Do()
}

// UpdateNodeAttributesV2
//
// PARAMS:
//   - request: the arguments to UpdateNodeAttributesV2
//
// RETURNS:
//   - UpdateNodeAttributesV2Response: The return type of the UpdateNodeAttributesV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateNodeAttributesV2(request *UpdateNodeAttributesV2Request) (*UpdateNodeAttributesV2Response, error) {
	result := &UpdateNodeAttributesV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateNodeAttributesV2Uri(util.StringValue(request.ClusterID), util.StringValue(request.InstanceID))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpgradeAddon
//
// PARAMS:
//   - request: the arguments to UpgradeAddon
//
// RETURNS:
//   - UpgradeAddonResponse: The return type of the UpgradeAddon interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpgradeAddon(request *UpgradeAddonRequest) (*UpgradeAddonResponse, error) {
	result := &UpgradeAddonResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpgradeAddonUri(util.StringValue(request.ClusterID))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ViewTaskDetailsV2
//
// PARAMS:
//   - request: the arguments to ViewTaskDetailsV2
//
// RETURNS:
//   - ViewTaskDetailsV2Response: The return type of the ViewTaskDetailsV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ViewTaskDetailsV2(request *ViewTaskDetailsV2Request) (*ViewTaskDetailsV2Response, error) {
	result := &ViewTaskDetailsV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getViewTaskDetailsV2Uri(util.StringValue(request.TaskType), util.StringValue(request.TaskID))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}
