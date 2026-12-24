package aihc

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
	"github.com/baidubce/baiducloud-go-sdk/core/http"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
)

const ()

// BatchStopTrainingTasksV2
//
// PARAMS:
//   - request: the arguments to BatchStopTrainingTasksV2
//
// RETURNS:
//   - BatchStopTrainingTasksV2Response: The return type of the BatchStopTrainingTasksV2 interface.
//   - error: nil if success otherwise the specific error
func (c *Client) BatchStopTrainingTasksV2(request *BatchStopTrainingTasksV2Request) (*BatchStopTrainingTasksV2Response, error) {
	result := &BatchStopTrainingTasksV2Response{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getBatchStopTrainingTasksV2Uri()).
		WithQueryParamFilter("action", "BatchStopJobs").
		WithQueryParamFilter("resourcePoolId", "xxxx").
		WithQueryParamFilter("queueID", "xxxx").
		WithQueryParamFilter("queueID", util.StringValue(request.QueueID)).
		WithQueryParamFilter("resourcePoolId", util.StringValue(request.ResourcePoolId)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateDataset
//
// PARAMS:
//   - request: the arguments to CreateDataset
//
// RETURNS:
//   - CreateDatasetResponse: The return type of the CreateDataset interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateDataset(request *CreateDatasetRequest) (*CreateDatasetResponse, error) {
	result := &CreateDatasetResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateDatasetUri()).
		WithQueryParamFilter("action", "CreateDataset").
		WithHeader("Version", "v2").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateDatasetVersion
//
// PARAMS:
//   - request: the arguments to CreateDatasetVersion
//
// RETURNS:
//   - CreateDatasetVersionResponse: The return type of the CreateDatasetVersion interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateDatasetVersion(request *CreateDatasetVersionRequest) (*CreateDatasetVersionResponse, error) {
	result := &CreateDatasetVersionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateDatasetVersionUri()).
		WithQueryParamFilter("action", "CreateDatasetVersion").
		WithQueryParamFilter("datasetId", util.StringValue(request.DatasetId)).
		WithHeader("Version", "v2").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateGroupService
//
// PARAMS:
//   - request: the arguments to CreateGroupService
//
// RETURNS:
//   - CreateGroupServiceResponse: The return type of the CreateGroupService interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateGroupService(request *CreateGroupServiceRequest) (*CreateGroupServiceResponse, error) {
	result := &CreateGroupServiceResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateGroupServiceUri()).
		WithQueryParamFilter("action", "CreateGroupService").
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithHeader("Version", "v2").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateJob
//
// PARAMS:
//   - request: the arguments to CreateJob
//
// RETURNS:
//   - CreateJobResponse: The return type of the CreateJob interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateJob(request *CreateJobRequest) (*CreateJobResponse, error) {
	result := &CreateJobResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateJobUri()).
		WithQueryParamFilter("action", "CreateJob").
		WithQueryParamFilter("resourcePoolId", "xxxx").
		WithQueryParamFilter("queueID", "xxxx").
		WithQueryParamFilter("resourcePoolId", util.StringValue(request.ResourcePoolId)).
		WithQueryParamFilter("queueID", util.StringValue(request.QueueID)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateModel
//
// PARAMS:
//   - request: the arguments to CreateModel
//
// RETURNS:
//   - CreateModelResponse: The return type of the CreateModel interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateModel(request *CreateModelRequest) (*CreateModelResponse, error) {
	result := &CreateModelResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateModelUri()).
		WithQueryParamFilter("action", "CreateModel").
		WithHeader("Version", "v2").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateModelVersion
//
// PARAMS:
//   - request: the arguments to CreateModelVersion
//
// RETURNS:
//   - CreateModelVersionResponse: The return type of the CreateModelVersion interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateModelVersion(request *CreateModelVersionRequest) (*CreateModelVersionResponse, error) {
	result := &CreateModelVersionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateModelVersionUri()).
		WithQueryParamFilter("action", "CreateModelVersion").
		WithQueryParamFilter("modelId", util.StringValue(request.ModelId)).
		WithHeader("Version", "v2").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateService
//
// PARAMS:
//   - request: the arguments to CreateService
//
// RETURNS:
//   - CreateServiceResponse: The return type of the CreateService interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateService(request *CreateServiceRequest) (*CreateServiceResponse, error) {
	result := &CreateServiceResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateServiceUri()).
		WithQueryParamFilter("action", "CreateService").
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithHeader("Version", "v2").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteDataset
//
// PARAMS:
//   - request: the arguments to DeleteDataset
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteDataset(request *DeleteDatasetRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteDatasetUri()).
		WithQueryParamFilter("action", "DeleteDataset").
		WithQueryParamFilter("datasetId", util.StringValue(request.DatasetId)).
		WithHeader("Version", "v2").
		Do()
}

// DeleteDatasetVersion
//
// PARAMS:
//   - request: the arguments to DeleteDatasetVersion
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteDatasetVersion(request *DeleteDatasetVersionRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteDatasetVersionUri()).
		WithQueryParamFilter("action", "DeleteDatasetVersion").
		WithQueryParamFilter("datasetId", util.StringValue(request.DatasetId)).
		WithQueryParamFilter("versionId", util.StringValue(request.VersionId)).
		WithHeader("Version", "v2").
		Do()
}

// DeleteGroupService
//
// PARAMS:
//   - request: the arguments to DeleteGroupService
//
// RETURNS:
//   - DeleteGroupServiceResponse: The return type of the DeleteGroupService interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteGroupService(request *DeleteGroupServiceRequest) (*DeleteGroupServiceResponse, error) {
	result := &DeleteGroupServiceResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteGroupServiceUri()).
		WithQueryParamFilter("action", "DeleteGroupService").
		WithQueryParamFilter("serviceGroupId", util.StringValue(request.ServiceGroupId)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteJob
//
// PARAMS:
//   - request: the arguments to DeleteJob
//
// RETURNS:
//   - DeleteJobResponse: The return type of the DeleteJob interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteJob(request *DeleteJobRequest) (*DeleteJobResponse, error) {
	result := &DeleteJobResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteJobUri()).
		WithQueryParamFilter("action", "DeleteJob").
		WithQueryParamFilter("resourcePoolId", "xxxx").
		WithQueryParamFilter("queueID", "xxxx").
		WithQueryParamFilter("resourcePoolId", util.StringValue(request.ResourcePoolId)).
		WithQueryParamFilter("queueID", util.StringValue(request.QueueID)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteModel
//
// PARAMS:
//   - request: the arguments to DeleteModel
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteModel(request *DeleteModelRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteModelUri()).
		WithQueryParamFilter("action", "DeleteModel").
		WithQueryParamFilter("modelId", util.StringValue(request.ModelId)).
		WithHeader("Version", "v2").
		Do()
}

// DeleteModelVersion
//
// PARAMS:
//   - request: the arguments to DeleteModelVersion
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteModelVersion(request *DeleteModelVersionRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteModelVersionUri()).
		WithQueryParamFilter("action", "DeleteModelVersion").
		WithQueryParamFilter("modelId", util.StringValue(request.ModelId)).
		WithQueryParamFilter("versionId", util.StringValue(request.VersionId)).
		WithHeader("Version", "v2").
		Do()
}

// DeleteService
//
// PARAMS:
//   - request: the arguments to DeleteService
//
// RETURNS:
//   - DeleteServiceResponse: The return type of the DeleteService interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteService(request *DeleteServiceRequest) (*DeleteServiceResponse, error) {
	result := &DeleteServiceResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteServiceUri()).
		WithQueryParamFilter("action", "DeleteService").
		WithQueryParamFilter("serviceId", util.StringValue(request.ServiceId)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteServicePod
//
// PARAMS:
//   - request: the arguments to DeleteServicePod
//
// RETURNS:
//   - DeleteServicePodResponse: The return type of the DeleteServicePod interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteServicePod(request *DeleteServicePodRequest) (*DeleteServicePodResponse, error) {
	result := &DeleteServicePodResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteServicePodUri()).
		WithQueryParamFilter("action", "DeleteServicePod").
		WithQueryParamFilter("serviceId", util.StringValue(request.ServiceId)).
		WithQueryParamFilter("instanceId", util.StringValue(request.InstanceId)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeDataset
//
// PARAMS:
//   - request: the arguments to DescribeDataset
//
// RETURNS:
//   - DescribeDatasetResponse: The return type of the DescribeDataset interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeDataset(request *DescribeDatasetRequest) (*DescribeDatasetResponse, error) {
	result := &DescribeDatasetResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeDatasetUri()).
		WithQueryParamFilter("action", "DescribeDataset").
		WithQueryParamFilter("datasetId", util.StringValue(request.DatasetId)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeDatasetVersion
//
// PARAMS:
//   - request: the arguments to DescribeDatasetVersion
//
// RETURNS:
//   - DescribeDatasetVersionResponse: The return type of the DescribeDatasetVersion interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeDatasetVersion(request *DescribeDatasetVersionRequest) (*DescribeDatasetVersionResponse, error) {
	result := &DescribeDatasetVersionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeDatasetVersionUri()).
		WithQueryParamFilter("action", "DescribeDatasetVersion").
		WithQueryParamFilter("datasetId", util.StringValue(request.DatasetId)).
		WithQueryParamFilter("versionId", util.StringValue(request.VersionId)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeDatasetVersions
//
// PARAMS:
//   - request: the arguments to DescribeDatasetVersions
//
// RETURNS:
//   - DescribeDatasetVersionsResponse: The return type of the DescribeDatasetVersions interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeDatasetVersions(request *DescribeDatasetVersionsRequest) (*DescribeDatasetVersionsResponse, error) {
	result := &DescribeDatasetVersionsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeDatasetVersionsUri()).
		WithQueryParamFilter("action", "DescribeDatasetVersions").
		WithQueryParamFilter("datasetId", util.StringValue(request.DatasetId)).
		WithQueryParamFilter("pageNumber", util.Int32Value(request.PageNumber)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeDatasets
//
// PARAMS:
//   - request: the arguments to DescribeDatasets
//
// RETURNS:
//   - DescribeDatasetsResponse: The return type of the DescribeDatasets interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeDatasets(request *DescribeDatasetsRequest) (*DescribeDatasetsResponse, error) {
	result := &DescribeDatasetsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeDatasetsUri()).
		WithQueryParamFilter("action", "DescribeDatasets").
		WithQueryParamFilter("keyword", util.StringValue(request.Keyword)).
		WithQueryParamFilter("storageType", util.StringValue(request.StorageType)).
		WithQueryParamFilter("storageInstances", util.StringValue(request.StorageInstances)).
		WithQueryParamFilter("importFormat", util.StringValue(request.ImportFormat)).
		WithQueryParamFilter("pageNumber", util.Int32Value(request.PageNumber)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeGroupService
//
// PARAMS:
//   - request: the arguments to DescribeGroupService
//
// RETURNS:
//   - DescribeGroupServiceResponse: The return type of the DescribeGroupService interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeGroupService(request *DescribeGroupServiceRequest) (*DescribeGroupServiceResponse, error) {
	result := &DescribeGroupServiceResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeGroupServiceUri()).
		WithQueryParamFilter("action", "DescribeGroupService").
		WithQueryParamFilter("serviceGroupId", util.StringValue(request.ServiceGroupId)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeGroupServiceAccess
//
// PARAMS:
//   - request: the arguments to DescribeGroupServiceAccess
//
// RETURNS:
//   - DescribeGroupServiceAccessResponse: The return type of the DescribeGroupServiceAccess interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeGroupServiceAccess(request *DescribeGroupServiceAccessRequest) (*DescribeGroupServiceAccessResponse, error) {
	result := &DescribeGroupServiceAccessResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeGroupServiceAccessUri()).
		WithQueryParamFilter("action", "DescribeGroupServiceAccess").
		WithQueryParamFilter("serviceGroupId", util.StringValue(request.ServiceGroupId)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeGroupServices
//
// PARAMS:
//   - request: the arguments to DescribeGroupServices
//
// RETURNS:
//   - DescribeGroupServicesResponse: The return type of the DescribeGroupServices interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeGroupServices(request *DescribeGroupServicesRequest) (*DescribeGroupServicesResponse, error) {
	result := &DescribeGroupServicesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeGroupServicesUri()).
		WithQueryParamFilter("action", "DescribeGroupServices").
		WithQueryParamFilter("description", util.StringValue(request.Description)).
		WithHeader("Version", "v2").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeJob
//
// PARAMS:
//   - request: the arguments to DescribeJob
//
// RETURNS:
//   - DescribeJobResponse: The return type of the DescribeJob interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeJob(request *DescribeJobRequest) (*DescribeJobResponse, error) {
	result := &DescribeJobResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeJobUri()).
		WithQueryParamFilter("action", "DescribeJob").
		WithQueryParamFilter("resourcePoolId", "xxxx").
		WithQueryParamFilter("queueID", "xxx").
		WithQueryParamFilter("resourcePoolId", util.StringValue(request.ResourcePoolId)).
		WithQueryParamFilter("queueID", util.StringValue(request.QueueID)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeJobEvents
//
// PARAMS:
//   - request: the arguments to DescribeJobEvents
//
// RETURNS:
//   - DescribeJobEventsResponse: The return type of the DescribeJobEvents interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeJobEvents(request *DescribeJobEventsRequest) (*DescribeJobEventsResponse, error) {
	result := &DescribeJobEventsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeJobEventsUri()).
		WithQueryParamFilter("action", "DescribeJobEvents").
		WithQueryParamFilter("resourcePoolId", "xxxx").
		WithQueryParamFilter("queueID", "xxxx").
		WithQueryParamFilter("resourcePoolId", util.StringValue(request.ResourcePoolId)).
		WithQueryParamFilter("queueID", util.StringValue(request.QueueID)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeJobLogs
//
// PARAMS:
//   - request: the arguments to DescribeJobLogs
//
// RETURNS:
//   - DescribeJobLogsResponse: The return type of the DescribeJobLogs interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeJobLogs(request *DescribeJobLogsRequest) (*DescribeJobLogsResponse, error) {
	result := &DescribeJobLogsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeJobLogsUri()).
		WithQueryParamFilter("action", "DescribeJobLogs").
		WithQueryParamFilter("resourcePoolId", "xxxx").
		WithQueryParamFilter("queueID", "xxxx").
		WithQueryParamFilter("resourcePoolId", util.StringValue(request.ResourcePoolId)).
		WithQueryParamFilter("queueID", util.StringValue(request.QueueID)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeJobMetrics
//
// PARAMS:
//   - request: the arguments to DescribeJobMetrics
//
// RETURNS:
//   - DescribeJobMetricsResponse: The return type of the DescribeJobMetrics interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeJobMetrics(request *DescribeJobMetricsRequest) (*DescribeJobMetricsResponse, error) {
	result := &DescribeJobMetricsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeJobMetricsUri()).
		WithQueryParamFilter("action", "DescribeJobMetrics").
		WithQueryParamFilter("resourcePoolId", "xxxx").
		WithQueryParamFilter("queueID", "xxxx").
		WithQueryParamFilter("resourcePoolId", util.StringValue(request.ResourcePoolId)).
		WithQueryParamFilter("queueID", util.StringValue(request.QueueID)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeJobNodes
//
// PARAMS:
//   - request: the arguments to DescribeJobNodes
//
// RETURNS:
//   - DescribeJobNodesResponse: The return type of the DescribeJobNodes interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeJobNodes(request *DescribeJobNodesRequest) (*DescribeJobNodesResponse, error) {
	result := &DescribeJobNodesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeJobNodesUri()).
		WithQueryParamFilter("action", "DescribeJobNodes").
		WithQueryParamFilter("resourcePoolId", "xxxx").
		WithQueryParamFilter("queueID", "xxxx").
		WithQueryParamFilter("resourcePoolId", util.StringValue(request.ResourcePoolId)).
		WithQueryParamFilter("queueID", util.StringValue(request.QueueID)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeJobWebterminal
//
// PARAMS:
//   - request: the arguments to DescribeJobWebterminal
//
// RETURNS:
//   - DescribeJobWebterminalResponse: The return type of the DescribeJobWebterminal interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeJobWebterminal(request *DescribeJobWebterminalRequest) (*DescribeJobWebterminalResponse, error) {
	result := &DescribeJobWebterminalResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeJobWebterminalUri()).
		WithQueryParamFilter("action", "DescribeJobWebterminal").
		WithQueryParamFilter("resourcePoolId", "xxxx").
		WithQueryParamFilter("queueID", "xxxx").
		WithQueryParamFilter("resourcePoolId", util.StringValue(request.ResourcePoolId)).
		WithQueryParamFilter("queueID", util.StringValue(request.QueueID)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeJobs
//
// PARAMS:
//   - request: the arguments to DescribeJobs
//
// RETURNS:
//   - DescribeJobsResponse: The return type of the DescribeJobs interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeJobs(request *DescribeJobsRequest) (*DescribeJobsResponse, error) {
	result := &DescribeJobsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeJobsUri()).
		WithQueryParamFilter("action", "DescribeJobs").
		WithQueryParamFilter("resourcePoolId", "xxxx").
		WithQueryParamFilter("resourcePoolId", util.StringValue(request.ResourcePoolId)).
		WithQueryParamFilter("queueID", util.StringValue(request.QueueID)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeModel
//
// PARAMS:
//   - request: the arguments to DescribeModel
//
// RETURNS:
//   - DescribeModelResponse: The return type of the DescribeModel interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeModel(request *DescribeModelRequest) (*DescribeModelResponse, error) {
	result := &DescribeModelResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeModelUri()).
		WithQueryParamFilter("action", "DescribeModel").
		WithQueryParamFilter("modelId", util.StringValue(request.ModelId)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeModelVersion
//
// PARAMS:
//   - request: the arguments to DescribeModelVersion
//
// RETURNS:
//   - DescribeModelVersionResponse: The return type of the DescribeModelVersion interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeModelVersion(request *DescribeModelVersionRequest) (*DescribeModelVersionResponse, error) {
	result := &DescribeModelVersionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeModelVersionUri()).
		WithQueryParamFilter("action", "DescribeModelVersion").
		WithQueryParamFilter("modelId", util.StringValue(request.ModelId)).
		WithQueryParamFilter("versionId", util.StringValue(request.VersionId)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeModelVersions
//
// PARAMS:
//   - request: the arguments to DescribeModelVersions
//
// RETURNS:
//   - DescribeModelVersionsResponse: The return type of the DescribeModelVersions interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeModelVersions(request *DescribeModelVersionsRequest) (*DescribeModelVersionsResponse, error) {
	result := &DescribeModelVersionsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeModelVersionsUri()).
		WithQueryParamFilter("action", "DescribeModelVersions").
		WithQueryParamFilter("modelId", util.StringValue(request.ModelId)).
		WithQueryParamFilter("pageNumber", util.Int32Value(request.PageNumber)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeModels
//
// PARAMS:
//   - request: the arguments to DescribeModels
//
// RETURNS:
//   - DescribeModelsResponse: The return type of the DescribeModels interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeModels(request *DescribeModelsRequest) (*DescribeModelsResponse, error) {
	result := &DescribeModelsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeModelsUri()).
		WithQueryParamFilter("action", "DescribeModels").
		WithQueryParamFilter("keyword", util.StringValue(request.Keyword)).
		WithQueryParamFilter("pageNumber", util.Int32Value(request.PageNumber)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribePodEvents
//
// PARAMS:
//   - request: the arguments to DescribePodEvents
//
// RETURNS:
//   - DescribePodEventsResponse: The return type of the DescribePodEvents interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribePodEvents(request *DescribePodEventsRequest) (*DescribePodEventsResponse, error) {
	result := &DescribePodEventsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribePodEventsUri()).
		WithQueryParamFilter("action", "DescribePodEvents").
		WithQueryParamFilter("resourcePoolId", "xxxx").
		WithQueryParamFilter("queueID", "xxxx").
		WithQueryParamFilter("resourcePoolId", util.StringValue(request.ResourcePoolId)).
		WithQueryParamFilter("queueID", util.StringValue(request.QueueID)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeService
//
// PARAMS:
//   - request: the arguments to DescribeService
//
// RETURNS:
//   - DescribeServiceResponse: The return type of the DescribeService interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeService(request *DescribeServiceRequest) (*DescribeServiceResponse, error) {
	result := &DescribeServiceResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeServiceUri()).
		WithQueryParamFilter("action", "DescribeService").
		WithQueryParamFilter("serviceId", util.StringValue(request.ServiceId)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeServiceChangelog
//
// PARAMS:
//   - request: the arguments to DescribeServiceChangelog
//
// RETURNS:
//   - DescribeServiceChangelogResponse: The return type of the DescribeServiceChangelog interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeServiceChangelog(request *DescribeServiceChangelogRequest) (*DescribeServiceChangelogResponse, error) {
	result := &DescribeServiceChangelogResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeServiceChangelogUri()).
		WithQueryParamFilter("action", "DescribeServiceChangelog").
		WithQueryParamFilter("changeId", util.StringValue(request.ChangeId)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeServiceChangelogs
//
// PARAMS:
//   - request: the arguments to DescribeServiceChangelogs
//
// RETURNS:
//   - DescribeServiceChangelogsResponse: The return type of the DescribeServiceChangelogs interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeServiceChangelogs(request *DescribeServiceChangelogsRequest) (*DescribeServiceChangelogsResponse, error) {
	result := &DescribeServiceChangelogsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeServiceChangelogsUri()).
		WithQueryParamFilter("action", "DescribeServiceChangelogs").
		WithQueryParamFilter("serviceId", util.StringValue(request.ServiceId)).
		WithQueryParamFilter("changeType", util.Int32Value(request.ChangeType)).
		WithQueryParamFilter("order", util.StringValue(request.Order)).
		WithQueryParamFilter("orderBy", util.StringValue(request.OrderBy)).
		WithQueryParamFilter("pageNumber", util.Int32Value(request.PageNumber)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeServiceLogs
//
// PARAMS:
//   - request: the arguments to DescribeServiceLogs
//
// RETURNS:
//   - DescribeServiceLogsResponse: The return type of the DescribeServiceLogs interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeServiceLogs(request *DescribeServiceLogsRequest) (*DescribeServiceLogsResponse, error) {
	result := &DescribeServiceLogsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeServiceLogsUri()).
		WithQueryParamFilter("action", "DescribeServiceLogs").
		WithHeader("Version", "v2").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeServicePodGroups
//
// PARAMS:
//   - request: the arguments to DescribeServicePodGroups
//
// RETURNS:
//   - DescribeServicePodGroupsResponse: The return type of the DescribeServicePodGroups interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeServicePodGroups(request *DescribeServicePodGroupsRequest) (*DescribeServicePodGroupsResponse, error) {
	result := &DescribeServicePodGroupsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeServicePodGroupsUri()).
		WithQueryParamFilter("action", "DescribeServicePodGroups").
		WithQueryParamFilter("serviceId", util.StringValue(request.ServiceId)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeServicePods
//
// PARAMS:
//   - request: the arguments to DescribeServicePods
//
// RETURNS:
//   - DescribeServicePodsResponse: The return type of the DescribeServicePods interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeServicePods(request *DescribeServicePodsRequest) (*DescribeServicePodsResponse, error) {
	result := &DescribeServicePodsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeServicePodsUri()).
		WithQueryParamFilter("action", "DescribeServicePods").
		WithQueryParamFilter("serviceId", util.StringValue(request.ServiceId)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeServiceStatus
//
// PARAMS:
//   - request: the arguments to DescribeServiceStatus
//
// RETURNS:
//   - DescribeServiceStatusResponse: The return type of the DescribeServiceStatus interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeServiceStatus(request *DescribeServiceStatusRequest) (*DescribeServiceStatusResponse, error) {
	result := &DescribeServiceStatusResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeServiceStatusUri()).
		WithQueryParamFilter("action", "DescribeServiceStatus").
		WithQueryParamFilter("serviceId", util.StringValue(request.ServiceId)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeServiceWebterminal
//
// PARAMS:
//   - request: the arguments to DescribeServiceWebterminal
//
// RETURNS:
//   - DescribeServiceWebterminalResponse: The return type of the DescribeServiceWebterminal interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeServiceWebterminal(request *DescribeServiceWebterminalRequest) (*DescribeServiceWebterminalResponse, error) {
	result := &DescribeServiceWebterminalResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeServiceWebterminalUri()).
		WithQueryParamFilter("action", "DescribeServiceWebterminal").
		WithHeader("Version", "v2").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeServices
//
// PARAMS:
//   - request: the arguments to DescribeServices
//
// RETURNS:
//   - DescribeServicesResponse: The return type of the DescribeServices interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeServices(request *DescribeServicesRequest) (*DescribeServicesResponse, error) {
	result := &DescribeServicesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeServicesUri()).
		WithQueryParamFilter("action", "DescribeServices").
		WithQueryParamFilter("pageNumber", util.Int32Value(request.PageNumber)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithQueryParamFilter("orderBy", util.StringValue(request.OrderBy)).
		WithQueryParamFilter("order", util.StringValue(request.Order)).
		WithQueryParamFilter("keyword", util.StringValue(request.Keyword)).
		WithQueryParamFilter("description", util.StringValue(request.Description)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DisableServicePod
//
// PARAMS:
//   - request: the arguments to DisableServicePod
//
// RETURNS:
//   - DisableServicePodResponse: The return type of the DisableServicePod interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DisableServicePod(request *DisableServicePodRequest) (*DisableServicePodResponse, error) {
	result := &DisableServicePodResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDisableServicePodUri()).
		WithQueryParamFilter("action", "DisableServicePod").
		WithQueryParamFilter("serviceId", util.StringValue(request.ServiceId)).
		WithQueryParamFilter("instanceId", util.StringValue(request.InstanceId)).
		WithQueryParamFilter("block", util.BoolValue(request.Block)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ModifyDataset
//
// PARAMS:
//   - request: the arguments to ModifyDataset
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) ModifyDataset(request *ModifyDatasetRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getModifyDatasetUri()).
		WithQueryParamFilter("action", "ModifyDataset").
		WithQueryParamFilter("datasetId", util.StringValue(request.DatasetId)).
		WithHeader("Version", "v2").
		WithBody(request).
		Do()
}

// ModifyJob
//
// PARAMS:
//   - request: the arguments to ModifyJob
//
// RETURNS:
//   - ModifyJobResponse: The return type of the ModifyJob interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ModifyJob(request *ModifyJobRequest) (*ModifyJobResponse, error) {
	result := &ModifyJobResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getModifyJobUri()).
		WithQueryParamFilter("action", "ModifyJob").
		WithQueryParamFilter("resourcePoolId", "xxxx").
		WithQueryParamFilter("queueID", "xxxx").
		WithQueryParamFilter("resourcePoolId", util.StringValue(request.ResourcePoolId)).
		WithQueryParamFilter("queueID", util.StringValue(request.QueueID)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ModifyModel
//
// PARAMS:
//   - request: the arguments to ModifyModel
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) ModifyModel(request *ModifyModelRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getModifyModelUri()).
		WithQueryParamFilter("action", "ModifyModel").
		WithQueryParamFilter("modelId", util.StringValue(request.ModelId)).
		WithHeader("Version", "v2").
		WithBody(request).
		Do()
}

// ModifyService
//
// PARAMS:
//   - request: the arguments to ModifyService
//
// RETURNS:
//   - ModifyServiceResponse: The return type of the ModifyService interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ModifyService(request *ModifyServiceRequest) (*ModifyServiceResponse, error) {
	result := &ModifyServiceResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getModifyServiceUri()).
		WithQueryParamFilter("action", "ModifyService").
		WithQueryParamFilter("serviceId", util.StringValue(request.ServiceId)).
		WithQueryParamFilter("description", util.StringValue(request.Description)).
		WithHeader("Version", "v2").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ModifyServiceNetConfig
//
// PARAMS:
//   - request: the arguments to ModifyServiceNetConfig
//
// RETURNS:
//   - ModifyServiceNetConfigResponse: The return type of the ModifyServiceNetConfig interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ModifyServiceNetConfig(request *ModifyServiceNetConfigRequest) (*ModifyServiceNetConfigResponse, error) {
	result := &ModifyServiceNetConfigResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getModifyServiceNetConfigUri()).
		WithQueryParamFilter("action", "ModifyServiceNetConfig").
		WithQueryParamFilter("serviceId", util.StringValue(request.ServiceId)).
		WithQueryParamFilter("publicAccess", util.BoolValue(request.PublicAccess)).
		WithQueryParamFilter("eip", util.StringValue(request.Eip)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ModifyServiceReplicas
//
// PARAMS:
//   - request: the arguments to ModifyServiceReplicas
//
// RETURNS:
//   - ModifyServiceReplicasResponse: The return type of the ModifyServiceReplicas interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ModifyServiceReplicas(request *ModifyServiceReplicasRequest) (*ModifyServiceReplicasResponse, error) {
	result := &ModifyServiceReplicasResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getModifyServiceReplicasUri()).
		WithQueryParamFilter("action", "ModifyServiceReplicas").
		WithQueryParamFilter("serviceId", util.StringValue(request.ServiceId)).
		WithQueryParamFilter("instanceCount", util.Int32Value(request.InstanceCount)).
		WithHeader("Version", "v2").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// StopJob
//
// PARAMS:
//   - request: the arguments to StopJob
//
// RETURNS:
//   - StopJobResponse: The return type of the StopJob interface.
//   - error: nil if success otherwise the specific error
func (c *Client) StopJob(request *StopJobRequest) (*StopJobResponse, error) {
	result := &StopJobResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getStopJobUri()).
		WithQueryParamFilter("action", "StopJob").
		WithQueryParamFilter("resourcePoolId", "xxxx").
		WithQueryParamFilter("queueID", "xxxx").
		WithQueryParamFilter("resourcePoolId", util.StringValue(request.ResourcePoolId)).
		WithQueryParamFilter("queueID", util.StringValue(request.QueueID)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}
