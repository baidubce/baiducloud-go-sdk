package apm

import (
	"fmt"

	"github.com/baidubce/baiducloud-go-sdk/bce"
	"github.com/baidubce/baiducloud-go-sdk/core/http"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
)

const ()

// AddAnnotationQueueItems
//
// PARAMS:
//   - request: the arguments to AddAnnotationQueueItems
//
// RETURNS:
//   - AddAnnotationQueueItemsResponse: The return type of the AddAnnotationQueueItems interface.
//   - error: nil if success otherwise the specific error
func (c *Client) AddAnnotationQueueItems(request *AddAnnotationQueueItemsRequest) (*AddAnnotationQueueItemsResponse, error) {
	result := &AddAnnotationQueueItemsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getAddAnnotationQueueItemsUri()).
		WithQueryParamFilter("action", "AddAnnotationQueueItems").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ApmCreateAlarmPolicy
//
// PARAMS:
//   - request: the arguments to ApmCreateAlarmPolicy
//
// RETURNS:
//   - ApmCreateAlarmPolicyResponse: The return type of the ApmCreateAlarmPolicy interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ApmCreateAlarmPolicy(request *ApmCreateAlarmPolicyRequest) (*ApmCreateAlarmPolicyResponse, error) {
	result := &ApmCreateAlarmPolicyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getApmCreateAlarmPolicyUri()).
		WithQueryParamFilter("action", "CreateAlarmPolicy").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ApmDeleteAlarmPolicy
//
// PARAMS:
//   - request: the arguments to ApmDeleteAlarmPolicy
//
// RETURNS:
//   - ApmDeleteAlarmPolicyResponse: The return type of the ApmDeleteAlarmPolicy interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ApmDeleteAlarmPolicy(request *ApmDeleteAlarmPolicyRequest) (*ApmDeleteAlarmPolicyResponse, error) {
	result := &ApmDeleteAlarmPolicyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getApmDeleteAlarmPolicyUri()).
		WithQueryParamFilter("action", "DeleteAlarmPolicy").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ApmDescribeAlarm
//
// PARAMS:
//   - request: the arguments to ApmDescribeAlarm
//
// RETURNS:
//   - ApmDescribeAlarmResponse: The return type of the ApmDescribeAlarm interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ApmDescribeAlarm(request *ApmDescribeAlarmRequest) (*ApmDescribeAlarmResponse, error) {
	result := &ApmDescribeAlarmResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getApmDescribeAlarmUri()).
		WithQueryParamFilter("action", "DescribeAlarm").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ApmDescribeAlarmMetrics
//
// PARAMS:
//   - request: the arguments to ApmDescribeAlarmMetrics
//
// RETURNS:
//   - ApmDescribeAlarmMetricsResponse: The return type of the ApmDescribeAlarmMetrics interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ApmDescribeAlarmMetrics(request *ApmDescribeAlarmMetricsRequest) (*ApmDescribeAlarmMetricsResponse, error) {
	result := &ApmDescribeAlarmMetricsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getApmDescribeAlarmMetricsUri()).
		WithQueryParamFilter("action", "DescribeAlarmMetrics").
		WithQueryParamFilter("locale", util.StringValue(request.Locale)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ApmDescribeAlarmPolicies
//
// PARAMS:
//   - request: the arguments to ApmDescribeAlarmPolicies
//
// RETURNS:
//   - ApmDescribeAlarmPoliciesResponse: The return type of the ApmDescribeAlarmPolicies interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ApmDescribeAlarmPolicies(request *ApmDescribeAlarmPoliciesRequest) (*ApmDescribeAlarmPoliciesResponse, error) {
	result := &ApmDescribeAlarmPoliciesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getApmDescribeAlarmPoliciesUri()).
		WithQueryParamFilter("action", "DescribeAlarmPolicies").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ApmDescribeAlarmPolicy
//
// PARAMS:
//   - request: the arguments to ApmDescribeAlarmPolicy
//
// RETURNS:
//   - ApmDescribeAlarmPolicyResponse: The return type of the ApmDescribeAlarmPolicy interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ApmDescribeAlarmPolicy(request *ApmDescribeAlarmPolicyRequest) (*ApmDescribeAlarmPolicyResponse, error) {
	result := &ApmDescribeAlarmPolicyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getApmDescribeAlarmPolicyUri()).
		WithQueryParamFilter("action", "DescribeAlarmPolicy").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ApmDescribeAlarms
//
// PARAMS:
//   - request: the arguments to ApmDescribeAlarms
//
// RETURNS:
//   - ApmDescribeAlarmsResponse: The return type of the ApmDescribeAlarms interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ApmDescribeAlarms(request *ApmDescribeAlarmsRequest) (*ApmDescribeAlarmsResponse, error) {
	result := &ApmDescribeAlarmsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getApmDescribeAlarmsUri()).
		WithQueryParamFilter("action", "DescribeAlarms").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ApmExportAlarmPolicies
//
// PARAMS:
//   - request: the arguments to ApmExportAlarmPolicies
//
// RETURNS:
//   - ApmExportAlarmPoliciesResponse: The return type of the ApmExportAlarmPolicies interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ApmExportAlarmPolicies(request *ApmExportAlarmPoliciesRequest) (*ApmExportAlarmPoliciesResponse, error) {
	result := &ApmExportAlarmPoliciesResponse{}
	var streamResp bce.StreamResponse
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getApmExportAlarmPoliciesUri()).
		WithQueryParamFilter("action", "ExportAlarmPolicies").
		WithBody(request).
		WithStreamResult(&streamResp).
		Do()
	if err != nil {
		return nil, err
	}
	result.ObjectContent = streamResp.Body
	return result, nil
}

// ApmUpdateAlarmPolicy
//
// PARAMS:
//   - request: the arguments to ApmUpdateAlarmPolicy
//
// RETURNS:
//   - ApmUpdateAlarmPolicyResponse: The return type of the ApmUpdateAlarmPolicy interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ApmUpdateAlarmPolicy(request *ApmUpdateAlarmPolicyRequest) (*ApmUpdateAlarmPolicyResponse, error) {
	result := &ApmUpdateAlarmPolicyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getApmUpdateAlarmPolicyUri()).
		WithQueryParamFilter("action", "UpdateAlarmPolicy").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ApmUpdateAlarmPolicyAction
//
// PARAMS:
//   - request: the arguments to ApmUpdateAlarmPolicyAction
//
// RETURNS:
//   - ApmUpdateAlarmPolicyActionResponse: The return type of the ApmUpdateAlarmPolicyAction interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ApmUpdateAlarmPolicyAction(request *ApmUpdateAlarmPolicyActionRequest) (*ApmUpdateAlarmPolicyActionResponse, error) {
	result := &ApmUpdateAlarmPolicyActionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getApmUpdateAlarmPolicyActionUri()).
		WithQueryParamFilter("action", "UpdateAlarmPolicyAction").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ApmUpdateAlarmPolicyState
//
// PARAMS:
//   - request: the arguments to ApmUpdateAlarmPolicyState
//
// RETURNS:
//   - ApmUpdateAlarmPolicyStateResponse: The return type of the ApmUpdateAlarmPolicyState interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ApmUpdateAlarmPolicyState(request *ApmUpdateAlarmPolicyStateRequest) (*ApmUpdateAlarmPolicyStateResponse, error) {
	result := &ApmUpdateAlarmPolicyStateResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getApmUpdateAlarmPolicyStateUri()).
		WithQueryParamFilter("action", "UpdateAlarmPolicyState").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// BindServiceTag
//
// PARAMS:
//   - request: the arguments to BindServiceTag
//
// RETURNS:
//   - BindServiceTagResponse: The return type of the BindServiceTag interface.
//   - error: nil if success otherwise the specific error
func (c *Client) BindServiceTag(request *BindServiceTagRequest) (*BindServiceTagResponse, error) {
	result := &BindServiceTagResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getBindServiceTagUri()).
		WithQueryParamFilter("action", "BindServiceTag").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CompareExperimentResults
//
// PARAMS:
//   - request: the arguments to CompareExperimentResults
//
// RETURNS:
//   - CompareExperimentResultsResponse: The return type of the CompareExperimentResults interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CompareExperimentResults(request *CompareExperimentResultsRequest) (*CompareExperimentResultsResponse, error) {
	result := &CompareExperimentResultsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCompareExperimentResultsUri()).
		WithQueryParamFilter("action", "CompareExperimentResults").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CopyDatasetRecords
//
// PARAMS:
//   - request: the arguments to CopyDatasetRecords
//
// RETURNS:
//   - CopyDatasetRecordsResponse: The return type of the CopyDatasetRecords interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CopyDatasetRecords(request *CopyDatasetRecordsRequest) (*CopyDatasetRecordsResponse, error) {
	result := &CopyDatasetRecordsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCopyDatasetRecordsUri()).
		WithQueryParamFilter("action", "CopyDatasetRecords").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateAgentApi
//
// PARAMS:
//   - request: the arguments to CreateAgentApi
//
// RETURNS:
//   - CreateAgentApiResponse: The return type of the CreateAgentApi interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateAgentApi(request *CreateAgentApiRequest) (*CreateAgentApiResponse, error) {
	result := &CreateAgentApiResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateAgentApiUri()).
		WithQueryParamFilter("action", "CreateAgentApi").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateAnnotationQueue
//
// PARAMS:
//   - request: the arguments to CreateAnnotationQueue
//
// RETURNS:
//   - CreateAnnotationQueueResponse: The return type of the CreateAnnotationQueue interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateAnnotationQueue(request *CreateAnnotationQueueRequest) (*CreateAnnotationQueueResponse, error) {
	result := &CreateAnnotationQueueResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateAnnotationQueueUri()).
		WithQueryParamFilter("action", "CreateAnnotationQueue").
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
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateDatasetRecords
//
// PARAMS:
//   - request: the arguments to CreateDatasetRecords
//
// RETURNS:
//   - CreateDatasetRecordsResponse: The return type of the CreateDatasetRecords interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateDatasetRecords(request *CreateDatasetRecordsRequest) (*CreateDatasetRecordsResponse, error) {
	result := &CreateDatasetRecordsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateDatasetRecordsUri()).
		WithQueryParamFilter("action", "CreateDatasetRecords").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateEvaluationLLMApi
//
// PARAMS:
//   - request: the arguments to CreateEvaluationLLMApi
//
// RETURNS:
//   - CreateEvaluationLLMApiResponse: The return type of the CreateEvaluationLLMApi interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateEvaluationLLMApi(request *CreateEvaluationLLMApiRequest) (*CreateEvaluationLLMApiResponse, error) {
	result := &CreateEvaluationLLMApiResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateEvaluationLLMApiUri()).
		WithQueryParamFilter("action", "CreateEvaluationLLMApi").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateEvaluationRun
//
// PARAMS:
//   - request: the arguments to CreateEvaluationRun
//
// RETURNS:
//   - CreateEvaluationRunResponse: The return type of the CreateEvaluationRun interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateEvaluationRun(request *CreateEvaluationRunRequest) (*CreateEvaluationRunResponse, error) {
	result := &CreateEvaluationRunResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateEvaluationRunUri()).
		WithQueryParamFilter("action", "CreateEvaluationRun").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateEvaluationStrategy
//
// PARAMS:
//   - request: the arguments to CreateEvaluationStrategy
//
// RETURNS:
//   - CreateEvaluationStrategyResponse: The return type of the CreateEvaluationStrategy interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateEvaluationStrategy(request *CreateEvaluationStrategyRequest) (*CreateEvaluationStrategyResponse, error) {
	result := &CreateEvaluationStrategyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateEvaluationStrategyUri()).
		WithQueryParamFilter("action", "CreateEvaluationStrategy").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateEvaluator
//
// PARAMS:
//   - request: the arguments to CreateEvaluator
//
// RETURNS:
//   - CreateEvaluatorResponse: The return type of the CreateEvaluator interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateEvaluator(request *CreateEvaluatorRequest) (*CreateEvaluatorResponse, error) {
	result := &CreateEvaluatorResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateEvaluatorUri()).
		WithQueryParamFilter("action", "CreateEvaluator").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateExperimentRun
//
// PARAMS:
//   - request: the arguments to CreateExperimentRun
//
// RETURNS:
//   - CreateExperimentRunResponse: The return type of the CreateExperimentRun interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateExperimentRun(request *CreateExperimentRunRequest) (*CreateExperimentRunResponse, error) {
	result := &CreateExperimentRunResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateExperimentRunUri()).
		WithQueryParamFilter("action", "CreateExperimentRun").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateExperimentStrategy
//
// PARAMS:
//   - request: the arguments to CreateExperimentStrategy
//
// RETURNS:
//   - CreateExperimentStrategyResponse: The return type of the CreateExperimentStrategy interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateExperimentStrategy(request *CreateExperimentStrategyRequest) (*CreateExperimentStrategyResponse, error) {
	result := &CreateExperimentStrategyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateExperimentStrategyUri()).
		WithQueryParamFilter("action", "CreateExperimentStrategy").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateScoreConfig
//
// PARAMS:
//   - request: the arguments to CreateScoreConfig
//
// RETURNS:
//   - CreateScoreConfigResponse: The return type of the CreateScoreConfig interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateScoreConfig(request *CreateScoreConfigRequest) (*CreateScoreConfigResponse, error) {
	result := &CreateScoreConfigResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateScoreConfigUri()).
		WithQueryParamFilter("action", "CreateScoreConfig").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateSkill
//
// PARAMS:
//   - request: the arguments to CreateSkill
//
// RETURNS:
//   - CreateSkillResponse: The return type of the CreateSkill interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateSkill(request *CreateSkillRequest) (*CreateSkillResponse, error) {
	if request == nil {
		return nil, fmt.Errorf("apm: CreateSkill request is required")
	}
	result := &CreateSkillResponse{}
	err := c.uploadSkill(getCreateSkillUri(), "CreateSkill", "name", request.Name, request.Description, request.File, result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteAgentApi
//
// PARAMS:
//   - request: the arguments to DeleteAgentApi
//
// RETURNS:
//   - DeleteAgentApiResponse: The return type of the DeleteAgentApi interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteAgentApi(request *DeleteAgentApiRequest) (*DeleteAgentApiResponse, error) {
	result := &DeleteAgentApiResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteAgentApiUri()).
		WithQueryParamFilter("action", "DeleteAgentApi").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteAnnotationQueue
//
// PARAMS:
//   - request: the arguments to DeleteAnnotationQueue
//
// RETURNS:
//   - DeleteAnnotationQueueResponse: The return type of the DeleteAnnotationQueue interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteAnnotationQueue(request *DeleteAnnotationQueueRequest) (*DeleteAnnotationQueueResponse, error) {
	result := &DeleteAnnotationQueueResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteAnnotationQueueUri()).
		WithQueryParamFilter("action", "DeleteAnnotationQueue").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteAnnotationQueueItems
//
// PARAMS:
//   - request: the arguments to DeleteAnnotationQueueItems
//
// RETURNS:
//   - DeleteAnnotationQueueItemsResponse: The return type of the DeleteAnnotationQueueItems interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteAnnotationQueueItems(request *DeleteAnnotationQueueItemsRequest) (*DeleteAnnotationQueueItemsResponse, error) {
	result := &DeleteAnnotationQueueItemsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteAnnotationQueueItemsUri()).
		WithQueryParamFilter("action", "DeleteAnnotationQueueItems").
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
//   - DeleteDatasetResponse: The return type of the DeleteDataset interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteDataset(request *DeleteDatasetRequest) (*DeleteDatasetResponse, error) {
	result := &DeleteDatasetResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteDatasetUri()).
		WithQueryParamFilter("action", "DeleteDataset").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteDatasetRecords
//
// PARAMS:
//   - request: the arguments to DeleteDatasetRecords
//
// RETURNS:
//   - DeleteDatasetRecordsResponse: The return type of the DeleteDatasetRecords interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteDatasetRecords(request *DeleteDatasetRecordsRequest) (*DeleteDatasetRecordsResponse, error) {
	result := &DeleteDatasetRecordsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteDatasetRecordsUri()).
		WithQueryParamFilter("action", "DeleteDatasetRecords").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteEvaluationLLMApi
//
// PARAMS:
//   - request: the arguments to DeleteEvaluationLLMApi
//
// RETURNS:
//   - DeleteEvaluationLLMApiResponse: The return type of the DeleteEvaluationLLMApi interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteEvaluationLLMApi(request *DeleteEvaluationLLMApiRequest) (*DeleteEvaluationLLMApiResponse, error) {
	result := &DeleteEvaluationLLMApiResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteEvaluationLLMApiUri()).
		WithQueryParamFilter("action", "DeleteEvaluationLLMApi").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteEvaluationStrategy
//
// PARAMS:
//   - request: the arguments to DeleteEvaluationStrategy
//
// RETURNS:
//   - DeleteEvaluationStrategyResponse: The return type of the DeleteEvaluationStrategy interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteEvaluationStrategy(request *DeleteEvaluationStrategyRequest) (*DeleteEvaluationStrategyResponse, error) {
	result := &DeleteEvaluationStrategyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteEvaluationStrategyUri()).
		WithQueryParamFilter("action", "DeleteEvaluationStrategy").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteEvaluator
//
// PARAMS:
//   - request: the arguments to DeleteEvaluator
//
// RETURNS:
//   - DeleteEvaluatorResponse: The return type of the DeleteEvaluator interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteEvaluator(request *DeleteEvaluatorRequest) (*DeleteEvaluatorResponse, error) {
	result := &DeleteEvaluatorResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteEvaluatorUri()).
		WithQueryParamFilter("action", "DeleteEvaluator").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteExperimentRuns
//
// PARAMS:
//   - request: the arguments to DeleteExperimentRuns
//
// RETURNS:
//   - DeleteExperimentRunsResponse: The return type of the DeleteExperimentRuns interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteExperimentRuns(request *DeleteExperimentRunsRequest) (*DeleteExperimentRunsResponse, error) {
	result := &DeleteExperimentRunsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteExperimentRunsUri()).
		WithQueryParamFilter("action", "DeleteExperimentRuns").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteExperimentStrategy
//
// PARAMS:
//   - request: the arguments to DeleteExperimentStrategy
//
// RETURNS:
//   - DeleteExperimentStrategyResponse: The return type of the DeleteExperimentStrategy interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteExperimentStrategy(request *DeleteExperimentStrategyRequest) (*DeleteExperimentStrategyResponse, error) {
	result := &DeleteExperimentStrategyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteExperimentStrategyUri()).
		WithQueryParamFilter("action", "DeleteExperimentStrategy").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeletePipelines
//
// PARAMS:
//   - request: the arguments to DeletePipelines
//
// RETURNS:
//   - DeletePipelinesResponse: The return type of the DeletePipelines interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeletePipelines(request *DeletePipelinesRequest) (*DeletePipelinesResponse, error) {
	result := &DeletePipelinesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeletePipelinesUri()).
		WithQueryParamFilter("action", "DeletePipelines").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteServices
//
// PARAMS:
//   - request: the arguments to DeleteServices
//
// RETURNS:
//   - DeleteServicesResponse: The return type of the DeleteServices interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteServices(request *DeleteServicesRequest) (*DeleteServicesResponse, error) {
	result := &DeleteServicesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteServicesUri()).
		WithQueryParamFilter("action", "DeleteServices").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteSkill
//
// PARAMS:
//   - request: the arguments to DeleteSkill
//
// RETURNS:
//   - DeleteSkillResponse: The return type of the DeleteSkill interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteSkill(request *DeleteSkillRequest) (*DeleteSkillResponse, error) {
	result := &DeleteSkillResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteSkillUri()).
		WithQueryParamFilter("action", "DeleteSkill").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeAgentApi
//
// PARAMS:
//   - request: the arguments to DescribeAgentApi
//
// RETURNS:
//   - DescribeAgentApiResponse: The return type of the DescribeAgentApi interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeAgentApi(request *DescribeAgentApiRequest) (*DescribeAgentApiResponse, error) {
	result := &DescribeAgentApiResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeAgentApiUri()).
		WithQueryParamFilter("action", "DescribeAgentApi").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeAgentApis
//
// PARAMS:
//   - request: the arguments to DescribeAgentApis
//
// RETURNS:
//   - DescribeAgentApisResponse: The return type of the DescribeAgentApis interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeAgentApis(request *DescribeAgentApisRequest) (*DescribeAgentApisResponse, error) {
	result := &DescribeAgentApisResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeAgentApisUri()).
		WithQueryParamFilter("action", "DescribeAgentApis").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeAgentMetricData
//
// PARAMS:
//   - request: the arguments to DescribeAgentMetricData
//
// RETURNS:
//   - DescribeAgentMetricDataResponse: The return type of the DescribeAgentMetricData interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeAgentMetricData(request *DescribeAgentMetricDataRequest) (*DescribeAgentMetricDataResponse, error) {
	result := &DescribeAgentMetricDataResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeAgentMetricDataUri()).
		WithQueryParamFilter("action", "DescribeAgentMetricData").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeAnnotation
//
// PARAMS:
//   - request: the arguments to DescribeAnnotation
//
// RETURNS:
//   - DescribeAnnotationResponse: The return type of the DescribeAnnotation interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeAnnotation(request *DescribeAnnotationRequest) (*DescribeAnnotationResponse, error) {
	result := &DescribeAnnotationResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeAnnotationUri()).
		WithQueryParamFilter("action", "DescribeAnnotation").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeAnnotationQueue
//
// PARAMS:
//   - request: the arguments to DescribeAnnotationQueue
//
// RETURNS:
//   - DescribeAnnotationQueueResponse: The return type of the DescribeAnnotationQueue interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeAnnotationQueue(request *DescribeAnnotationQueueRequest) (*DescribeAnnotationQueueResponse, error) {
	result := &DescribeAnnotationQueueResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeAnnotationQueueUri()).
		WithQueryParamFilter("action", "DescribeAnnotationQueue").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeAnnotationQueueAnnotators
//
// PARAMS:
//   - request: the arguments to DescribeAnnotationQueueAnnotators
//
// RETURNS:
//   - DescribeAnnotationQueueAnnotatorsResponse: The return type of the DescribeAnnotationQueueAnnotators interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeAnnotationQueueAnnotators(request *DescribeAnnotationQueueAnnotatorsRequest) (*DescribeAnnotationQueueAnnotatorsResponse, error) {
	result := &DescribeAnnotationQueueAnnotatorsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeAnnotationQueueAnnotatorsUri()).
		WithQueryParamFilter("action", "DescribeAnnotationQueueAnnotators").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeAnnotationQueueItems
//
// PARAMS:
//   - request: the arguments to DescribeAnnotationQueueItems
//
// RETURNS:
//   - DescribeAnnotationQueueItemsResponse: The return type of the DescribeAnnotationQueueItems interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeAnnotationQueueItems(request *DescribeAnnotationQueueItemsRequest) (*DescribeAnnotationQueueItemsResponse, error) {
	result := &DescribeAnnotationQueueItemsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeAnnotationQueueItemsUri()).
		WithQueryParamFilter("action", "DescribeAnnotationQueueItems").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeAnnotationQueues
//
// PARAMS:
//   - request: the arguments to DescribeAnnotationQueues
//
// RETURNS:
//   - DescribeAnnotationQueuesResponse: The return type of the DescribeAnnotationQueues interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeAnnotationQueues(request *DescribeAnnotationQueuesRequest) (*DescribeAnnotationQueuesResponse, error) {
	result := &DescribeAnnotationQueuesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeAnnotationQueuesUri()).
		WithQueryParamFilter("action", "DescribeAnnotationQueues").
		WithBody(request).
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
		WithMethod(http.POST).
		WithURL(getDescribeDatasetUri()).
		WithQueryParamFilter("action", "DescribeDataset").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeDatasetRecords
//
// PARAMS:
//   - request: the arguments to DescribeDatasetRecords
//
// RETURNS:
//   - DescribeDatasetRecordsResponse: The return type of the DescribeDatasetRecords interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeDatasetRecords(request *DescribeDatasetRecordsRequest) (*DescribeDatasetRecordsResponse, error) {
	result := &DescribeDatasetRecordsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeDatasetRecordsUri()).
		WithQueryParamFilter("action", "DescribeDatasetRecords").
		WithBody(request).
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
		WithMethod(http.POST).
		WithURL(getDescribeDatasetsUri()).
		WithQueryParamFilter("action", "DescribeDatasets").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeDatasourceSchemas
//
// PARAMS:
//   - request: the arguments to DescribeDatasourceSchemas
//
// RETURNS:
//   - DescribeDatasourceSchemasResponse: The return type of the DescribeDatasourceSchemas interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeDatasourceSchemas() (*DescribeDatasourceSchemasResponse, error) {
	result := &DescribeDatasourceSchemasResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeDatasourceSchemasUri()).
		WithQueryParamFilter("action", "DescribeDatasourceSchemas").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeDbStatement
//
// PARAMS:
//   - request: the arguments to DescribeDbStatement
//
// RETURNS:
//   - DescribeDbStatementResponse: The return type of the DescribeDbStatement interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeDbStatement(request *DescribeDbStatementRequest) (*DescribeDbStatementResponse, error) {
	result := &DescribeDbStatementResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeDbStatementUri()).
		WithQueryParamFilter("action", "DescribeDbStatement").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeDefaultConfig
//
// PARAMS:
//   - request: the arguments to DescribeDefaultConfig
//
// RETURNS:
//   - DescribeDefaultConfigResponse: The return type of the DescribeDefaultConfig interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeDefaultConfig() (*DescribeDefaultConfigResponse, error) {
	result := &DescribeDefaultConfigResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeDefaultConfigUri()).
		WithQueryParamFilter("action", "DescribeDefaultConfig").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeDimensionValues
//
// PARAMS:
//   - request: the arguments to DescribeDimensionValues
//
// RETURNS:
//   - DescribeDimensionValuesResponse: The return type of the DescribeDimensionValues interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeDimensionValues(request *DescribeDimensionValuesRequest) (*DescribeDimensionValuesResponse, error) {
	result := &DescribeDimensionValuesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeDimensionValuesUri(util.StringValue(request.Action))).
		WithQueryParamFilter("action", "DescribeDimensionValues").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeEnv
//
// PARAMS:
//   - request: the arguments to DescribeEnv
//
// RETURNS:
//   - DescribeEnvResponse: The return type of the DescribeEnv interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeEnv() (*DescribeEnvResponse, error) {
	result := &DescribeEnvResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeEnvUri()).
		WithQueryParamFilter("action", "DescribeEnv").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeEvaluationLLMApi
//
// PARAMS:
//   - request: the arguments to DescribeEvaluationLLMApi
//
// RETURNS:
//   - DescribeEvaluationLLMApiResponse: The return type of the DescribeEvaluationLLMApi interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeEvaluationLLMApi(request *DescribeEvaluationLLMApiRequest) (*DescribeEvaluationLLMApiResponse, error) {
	result := &DescribeEvaluationLLMApiResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeEvaluationLLMApiUri()).
		WithQueryParamFilter("action", "DescribeEvaluationLLMApi").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeEvaluationLLMApis
//
// PARAMS:
//   - request: the arguments to DescribeEvaluationLLMApis
//
// RETURNS:
//   - DescribeEvaluationLLMApisResponse: The return type of the DescribeEvaluationLLMApis interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeEvaluationLLMApis(request *DescribeEvaluationLLMApisRequest) (*DescribeEvaluationLLMApisResponse, error) {
	result := &DescribeEvaluationLLMApisResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeEvaluationLLMApisUri()).
		WithQueryParamFilter("action", "DescribeEvaluationLLMApis").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeEvaluationResult
//
// PARAMS:
//   - request: the arguments to DescribeEvaluationResult
//
// RETURNS:
//   - DescribeEvaluationResultResponse: The return type of the DescribeEvaluationResult interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeEvaluationResult(request *DescribeEvaluationResultRequest) (*DescribeEvaluationResultResponse, error) {
	result := &DescribeEvaluationResultResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeEvaluationResultUri()).
		WithQueryParamFilter("action", "DescribeEvaluationResult").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeEvaluationResultGroups
//
// PARAMS:
//   - request: the arguments to DescribeEvaluationResultGroups
//
// RETURNS:
//   - DescribeEvaluationResultGroupsResponse: The return type of the DescribeEvaluationResultGroups interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeEvaluationResultGroups(request *DescribeEvaluationResultGroupsRequest) (*DescribeEvaluationResultGroupsResponse, error) {
	result := &DescribeEvaluationResultGroupsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeEvaluationResultGroupsUri()).
		WithQueryParamFilter("action", "DescribeEvaluationResultGroups").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeEvaluationResults
//
// PARAMS:
//   - request: the arguments to DescribeEvaluationResults
//
// RETURNS:
//   - DescribeEvaluationResultsResponse: The return type of the DescribeEvaluationResults interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeEvaluationResults(request *DescribeEvaluationResultsRequest) (*DescribeEvaluationResultsResponse, error) {
	result := &DescribeEvaluationResultsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeEvaluationResultsUri()).
		WithQueryParamFilter("action", "DescribeEvaluationResults").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeEvaluationRun
//
// PARAMS:
//   - request: the arguments to DescribeEvaluationRun
//
// RETURNS:
//   - DescribeEvaluationRunResponse: The return type of the DescribeEvaluationRun interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeEvaluationRun(request *DescribeEvaluationRunRequest) (*DescribeEvaluationRunResponse, error) {
	result := &DescribeEvaluationRunResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeEvaluationRunUri()).
		WithQueryParamFilter("action", "DescribeEvaluationRun").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeEvaluationRunOverview
//
// PARAMS:
//   - request: the arguments to DescribeEvaluationRunOverview
//
// RETURNS:
//   - DescribeEvaluationRunOverviewResponse: The return type of the DescribeEvaluationRunOverview interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeEvaluationRunOverview(request *DescribeEvaluationRunOverviewRequest) (*DescribeEvaluationRunOverviewResponse, error) {
	result := &DescribeEvaluationRunOverviewResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeEvaluationRunOverviewUri()).
		WithQueryParamFilter("action", "DescribeEvaluationRunOverview").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeEvaluationRuns
//
// PARAMS:
//   - request: the arguments to DescribeEvaluationRuns
//
// RETURNS:
//   - DescribeEvaluationRunsResponse: The return type of the DescribeEvaluationRuns interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeEvaluationRuns(request *DescribeEvaluationRunsRequest) (*DescribeEvaluationRunsResponse, error) {
	result := &DescribeEvaluationRunsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeEvaluationRunsUri()).
		WithQueryParamFilter("action", "DescribeEvaluationRuns").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeEvaluationStrategies
//
// PARAMS:
//   - request: the arguments to DescribeEvaluationStrategies
//
// RETURNS:
//   - DescribeEvaluationStrategiesResponse: The return type of the DescribeEvaluationStrategies interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeEvaluationStrategies(request *DescribeEvaluationStrategiesRequest) (*DescribeEvaluationStrategiesResponse, error) {
	result := &DescribeEvaluationStrategiesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeEvaluationStrategiesUri()).
		WithQueryParamFilter("action", "DescribeEvaluationStrategies").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeEvaluationStrategy
//
// PARAMS:
//   - request: the arguments to DescribeEvaluationStrategy
//
// RETURNS:
//   - DescribeEvaluationStrategyResponse: The return type of the DescribeEvaluationStrategy interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeEvaluationStrategy(request *DescribeEvaluationStrategyRequest) (*DescribeEvaluationStrategyResponse, error) {
	result := &DescribeEvaluationStrategyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeEvaluationStrategyUri()).
		WithQueryParamFilter("action", "DescribeEvaluationStrategy").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeEvaluator
//
// PARAMS:
//   - request: the arguments to DescribeEvaluator
//
// RETURNS:
//   - DescribeEvaluatorResponse: The return type of the DescribeEvaluator interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeEvaluator(request *DescribeEvaluatorRequest) (*DescribeEvaluatorResponse, error) {
	result := &DescribeEvaluatorResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeEvaluatorUri()).
		WithQueryParamFilter("action", "DescribeEvaluator").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeEvaluatorTags
//
// PARAMS:
//   - request: the arguments to DescribeEvaluatorTags
//
// RETURNS:
//   - DescribeEvaluatorTagsResponse: The return type of the DescribeEvaluatorTags interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeEvaluatorTags(request *DescribeEvaluatorTagsRequest) (*DescribeEvaluatorTagsResponse, error) {
	result := &DescribeEvaluatorTagsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeEvaluatorTagsUri()).
		WithQueryParamFilter("action", "DescribeEvaluatorTags").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeEvaluators
//
// PARAMS:
//   - request: the arguments to DescribeEvaluators
//
// RETURNS:
//   - DescribeEvaluatorsResponse: The return type of the DescribeEvaluators interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeEvaluators(request *DescribeEvaluatorsRequest) (*DescribeEvaluatorsResponse, error) {
	result := &DescribeEvaluatorsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeEvaluatorsUri()).
		WithQueryParamFilter("action", "DescribeEvaluators").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeExceptions
//
// PARAMS:
//   - request: the arguments to DescribeExceptions
//
// RETURNS:
//   - DescribeExceptionsResponse: The return type of the DescribeExceptions interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeExceptions(request *DescribeExceptionsRequest) (*DescribeExceptionsResponse, error) {
	result := &DescribeExceptionsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeExceptionsUri()).
		WithQueryParamFilter("action", "DescribeExceptions").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeExperimentResults
//
// PARAMS:
//   - request: the arguments to DescribeExperimentResults
//
// RETURNS:
//   - DescribeExperimentResultsResponse: The return type of the DescribeExperimentResults interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeExperimentResults(request *DescribeExperimentResultsRequest) (*DescribeExperimentResultsResponse, error) {
	result := &DescribeExperimentResultsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeExperimentResultsUri()).
		WithQueryParamFilter("action", "DescribeExperimentResults").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeExperimentResultsStatistics
//
// PARAMS:
//   - request: the arguments to DescribeExperimentResultsStatistics
//
// RETURNS:
//   - DescribeExperimentResultsStatisticsResponse: The return type of the DescribeExperimentResultsStatistics interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeExperimentResultsStatistics(request *DescribeExperimentResultsStatisticsRequest) (*DescribeExperimentResultsStatisticsResponse, error) {
	result := &DescribeExperimentResultsStatisticsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeExperimentResultsStatisticsUri()).
		WithQueryParamFilter("action", "DescribeExperimentResultsStatistics").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeExperimentRun
//
// PARAMS:
//   - request: the arguments to DescribeExperimentRun
//
// RETURNS:
//   - DescribeExperimentRunResponse: The return type of the DescribeExperimentRun interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeExperimentRun(request *DescribeExperimentRunRequest) (*DescribeExperimentRunResponse, error) {
	result := &DescribeExperimentRunResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeExperimentRunUri()).
		WithQueryParamFilter("action", "DescribeExperimentRun").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeExperimentRuns
//
// PARAMS:
//   - request: the arguments to DescribeExperimentRuns
//
// RETURNS:
//   - DescribeExperimentRunsResponse: The return type of the DescribeExperimentRuns interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeExperimentRuns(request *DescribeExperimentRunsRequest) (*DescribeExperimentRunsResponse, error) {
	result := &DescribeExperimentRunsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeExperimentRunsUri()).
		WithQueryParamFilter("action", "DescribeExperimentRuns").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeExperimentStrategies
//
// PARAMS:
//   - request: the arguments to DescribeExperimentStrategies
//
// RETURNS:
//   - DescribeExperimentStrategiesResponse: The return type of the DescribeExperimentStrategies interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeExperimentStrategies(request *DescribeExperimentStrategiesRequest) (*DescribeExperimentStrategiesResponse, error) {
	result := &DescribeExperimentStrategiesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeExperimentStrategiesUri()).
		WithQueryParamFilter("action", "DescribeExperimentStrategies").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeExperimentStrategy
//
// PARAMS:
//   - request: the arguments to DescribeExperimentStrategy
//
// RETURNS:
//   - DescribeExperimentStrategyResponse: The return type of the DescribeExperimentStrategy interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeExperimentStrategy(request *DescribeExperimentStrategyRequest) (*DescribeExperimentStrategyResponse, error) {
	result := &DescribeExperimentStrategyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeExperimentStrategyUri()).
		WithQueryParamFilter("action", "DescribeExperimentStrategy").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeExperimentStrategyStatistics
//
// PARAMS:
//   - request: the arguments to DescribeExperimentStrategyStatistics
//
// RETURNS:
//   - DescribeExperimentStrategyStatisticsResponse: The return type of the DescribeExperimentStrategyStatistics interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeExperimentStrategyStatistics(request *DescribeExperimentStrategyStatisticsRequest) (*DescribeExperimentStrategyStatisticsResponse, error) {
	result := &DescribeExperimentStrategyStatisticsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeExperimentStrategyStatisticsUri()).
		WithQueryParamFilter("action", "DescribeExperimentStrategyStatistics").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeLLMDimensionValues
//
// PARAMS:
//   - request: the arguments to DescribeLLMDimensionValues
//
// RETURNS:
//   - DescribeLLMDimensionValuesResponse: The return type of the DescribeLLMDimensionValues interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeLLMDimensionValues(request *DescribeLLMDimensionValuesRequest) (*DescribeLLMDimensionValuesResponse, error) {
	result := &DescribeLLMDimensionValuesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeLLMDimensionValuesUri()).
		WithQueryParamFilter("action", "DescribeLLMDimensionValues").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeLLMMetricData
//
// PARAMS:
//   - request: the arguments to DescribeLLMMetricData
//
// RETURNS:
//   - DescribeLLMMetricDataResponse: The return type of the DescribeLLMMetricData interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeLLMMetricData(request *DescribeLLMMetricDataRequest) (*DescribeLLMMetricDataResponse, error) {
	result := &DescribeLLMMetricDataResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeLLMMetricDataUri()).
		WithQueryParamFilter("action", "DescribeLLMMetricData").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeLLMServices
//
// PARAMS:
//   - request: the arguments to DescribeLLMServices
//
// RETURNS:
//   - DescribeLLMServicesResponse: The return type of the DescribeLLMServices interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeLLMServices(request *DescribeLLMServicesRequest) (*DescribeLLMServicesResponse, error) {
	result := &DescribeLLMServicesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeLLMServicesUri()).
		WithQueryParamFilter("action", "DescribeLLMServices").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeLLMSession
//
// PARAMS:
//   - request: the arguments to DescribeLLMSession
//
// RETURNS:
//   - DescribeLLMSessionResponse: The return type of the DescribeLLMSession interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeLLMSession(request *DescribeLLMSessionRequest) (*DescribeLLMSessionResponse, error) {
	result := &DescribeLLMSessionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeLLMSessionUri()).
		WithQueryParamFilter("action", "DescribeLLMSession").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeLLMSessionTraces
//
// PARAMS:
//   - request: the arguments to DescribeLLMSessionTraces
//
// RETURNS:
//   - DescribeLLMSessionTracesResponse: The return type of the DescribeLLMSessionTraces interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeLLMSessionTraces(request *DescribeLLMSessionTracesRequest) (*DescribeLLMSessionTracesResponse, error) {
	result := &DescribeLLMSessionTracesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeLLMSessionTracesUri()).
		WithQueryParamFilter("action", "DescribeLLMSessionTraces").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeLLMSessions
//
// PARAMS:
//   - request: the arguments to DescribeLLMSessions
//
// RETURNS:
//   - DescribeLLMSessionsResponse: The return type of the DescribeLLMSessions interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeLLMSessions(request *DescribeLLMSessionsRequest) (*DescribeLLMSessionsResponse, error) {
	result := &DescribeLLMSessionsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeLLMSessionsUri()).
		WithQueryParamFilter("action", "DescribeLLMSessions").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeLLMSessionsStatistics
//
// PARAMS:
//   - request: the arguments to DescribeLLMSessionsStatistics
//
// RETURNS:
//   - DescribeLLMSessionsStatisticsResponse: The return type of the DescribeLLMSessionsStatistics interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeLLMSessionsStatistics(request *DescribeLLMSessionsStatisticsRequest) (*DescribeLLMSessionsStatisticsResponse, error) {
	result := &DescribeLLMSessionsStatisticsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeLLMSessionsStatisticsUri()).
		WithQueryParamFilter("action", "DescribeLLMSessionsStatistics").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeLLMSpans
//
// PARAMS:
//   - request: the arguments to DescribeLLMSpans
//
// RETURNS:
//   - DescribeLLMSpansResponse: The return type of the DescribeLLMSpans interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeLLMSpans(request *DescribeLLMSpansRequest) (*DescribeLLMSpansResponse, error) {
	result := &DescribeLLMSpansResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeLLMSpansUri()).
		WithQueryParamFilter("action", "DescribeLLMSpans").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeLLMTrace
//
// PARAMS:
//   - request: the arguments to DescribeLLMTrace
//
// RETURNS:
//   - DescribeLLMTraceResponse: The return type of the DescribeLLMTrace interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeLLMTrace(request *DescribeLLMTraceRequest) (*DescribeLLMTraceResponse, error) {
	result := &DescribeLLMTraceResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeLLMTraceUri()).
		WithQueryParamFilter("action", "DescribeLLMTrace").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeLLMTraces
//
// PARAMS:
//   - request: the arguments to DescribeLLMTraces
//
// RETURNS:
//   - DescribeLLMTracesResponse: The return type of the DescribeLLMTraces interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeLLMTraces(request *DescribeLLMTracesRequest) (*DescribeLLMTracesResponse, error) {
	result := &DescribeLLMTracesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeLLMTracesUri()).
		WithQueryParamFilter("action", "DescribeLLMTraces").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeLLMTracesStatistics
//
// PARAMS:
//   - request: the arguments to DescribeLLMTracesStatistics
//
// RETURNS:
//   - DescribeLLMTracesStatisticsResponse: The return type of the DescribeLLMTracesStatistics interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeLLMTracesStatistics(request *DescribeLLMTracesStatisticsRequest) (*DescribeLLMTracesStatisticsResponse, error) {
	result := &DescribeLLMTracesStatisticsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeLLMTracesStatisticsUri()).
		WithQueryParamFilter("action", "DescribeLLMTracesStatistics").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeLLMUsers
//
// PARAMS:
//   - request: the arguments to DescribeLLMUsers
//
// RETURNS:
//   - DescribeLLMUsersResponse: The return type of the DescribeLLMUsers interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeLLMUsers(request *DescribeLLMUsersRequest) (*DescribeLLMUsersResponse, error) {
	result := &DescribeLLMUsersResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeLLMUsersUri()).
		WithQueryParamFilter("action", "DescribeLLMUsers").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeMetricData
//
// PARAMS:
//   - request: the arguments to DescribeMetricData
//
// RETURNS:
//   - DescribeMetricDataResponse: The return type of the DescribeMetricData interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeMetricData(request *DescribeMetricDataRequest) (*DescribeMetricDataResponse, error) {
	result := &DescribeMetricDataResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeMetricDataUri(util.StringValue(request.Action))).
		WithQueryParamFilter("action", "DescribeMetricData").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribePipeline
//
// PARAMS:
//   - request: the arguments to DescribePipeline
//
// RETURNS:
//   - DescribePipelineResponse: The return type of the DescribePipeline interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribePipeline(request *DescribePipelineRequest) (*DescribePipelineResponse, error) {
	result := &DescribePipelineResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribePipelineUri()).
		WithQueryParamFilter("action", "DescribePipeline").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribePipelineStat
//
// PARAMS:
//   - request: the arguments to DescribePipelineStat
//
// RETURNS:
//   - DescribePipelineStatResponse: The return type of the DescribePipelineStat interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribePipelineStat(request *DescribePipelineStatRequest) (*DescribePipelineStatResponse, error) {
	result := &DescribePipelineStatResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribePipelineStatUri()).
		WithQueryParamFilter("action", "DescribePipelineStat").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribePipelines
//
// PARAMS:
//   - request: the arguments to DescribePipelines
//
// RETURNS:
//   - DescribePipelinesResponse: The return type of the DescribePipelines interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribePipelines(request *DescribePipelinesRequest) (*DescribePipelinesResponse, error) {
	result := &DescribePipelinesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribePipelinesUri()).
		WithQueryParamFilter("action", "DescribePipelines").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeRetentionLimit
//
// PARAMS:
//   - request: the arguments to DescribeRetentionLimit
//
// RETURNS:
//   - DescribeRetentionLimitResponse: The return type of the DescribeRetentionLimit interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeRetentionLimit() (*DescribeRetentionLimitResponse, error) {
	result := &DescribeRetentionLimitResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeRetentionLimitUri()).
		WithQueryParamFilter("action", "DescribeRetentionLimit").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeScoreConfig
//
// PARAMS:
//   - request: the arguments to DescribeScoreConfig
//
// RETURNS:
//   - DescribeScoreConfigResponse: The return type of the DescribeScoreConfig interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeScoreConfig(request *DescribeScoreConfigRequest) (*DescribeScoreConfigResponse, error) {
	result := &DescribeScoreConfigResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeScoreConfigUri()).
		WithQueryParamFilter("action", "DescribeScoreConfig").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeScoreConfigs
//
// PARAMS:
//   - request: the arguments to DescribeScoreConfigs
//
// RETURNS:
//   - DescribeScoreConfigsResponse: The return type of the DescribeScoreConfigs interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeScoreConfigs(request *DescribeScoreConfigsRequest) (*DescribeScoreConfigsResponse, error) {
	result := &DescribeScoreConfigsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeScoreConfigsUri()).
		WithQueryParamFilter("action", "DescribeScoreConfigs").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeServiceConfig
//
// PARAMS:
//   - request: the arguments to DescribeServiceConfig
//
// RETURNS:
//   - DescribeServiceConfigResponse: The return type of the DescribeServiceConfig interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeServiceConfig(request *DescribeServiceConfigRequest) (*DescribeServiceConfigResponse, error) {
	result := &DescribeServiceConfigResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeServiceConfigUri()).
		WithQueryParamFilter("action", "DescribeServiceConfig").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeServicesMetrics
//
// PARAMS:
//   - request: the arguments to DescribeServicesMetrics
//
// RETURNS:
//   - DescribeServicesMetricsResponse: The return type of the DescribeServicesMetrics interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeServicesMetrics(request *DescribeServicesMetricsRequest) (*DescribeServicesMetricsResponse, error) {
	result := &DescribeServicesMetricsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeServicesMetricsUri()).
		WithQueryParamFilter("action", "DescribeServicesMetrics").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeServicesNames
//
// PARAMS:
//   - request: the arguments to DescribeServicesNames
//
// RETURNS:
//   - DescribeServicesNamesResponse: The return type of the DescribeServicesNames interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeServicesNames(request *DescribeServicesNamesRequest) (*DescribeServicesNamesResponse, error) {
	result := &DescribeServicesNamesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeServicesNamesUri()).
		WithQueryParamFilter("action", "DescribeServicesNames").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeSkill
//
// PARAMS:
//   - request: the arguments to DescribeSkill
//
// RETURNS:
//   - DescribeSkillResponse: The return type of the DescribeSkill interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeSkill(request *DescribeSkillRequest) (*DescribeSkillResponse, error) {
	result := &DescribeSkillResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeSkillUri()).
		WithQueryParamFilter("action", "DescribeSkill").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeSkills
//
// PARAMS:
//   - request: the arguments to DescribeSkills
//
// RETURNS:
//   - DescribeSkillsResponse: The return type of the DescribeSkills interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeSkills(request *DescribeSkillsRequest) (*DescribeSkillsResponse, error) {
	result := &DescribeSkillsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeSkillsUri()).
		WithQueryParamFilter("action", "DescribeSkills").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeSpanFieldValues
//
// PARAMS:
//   - request: the arguments to DescribeSpanFieldValues
//
// RETURNS:
//   - DescribeSpanFieldValuesResponse: The return type of the DescribeSpanFieldValues interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeSpanFieldValues(request *DescribeSpanFieldValuesRequest) (*DescribeSpanFieldValuesResponse, error) {
	result := &DescribeSpanFieldValuesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeSpanFieldValuesUri(util.StringValue(request.Action))).
		WithQueryParamFilter("action", "DescribeSpanFieldValues").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeSpans
//
// PARAMS:
//   - request: the arguments to DescribeSpans
//
// RETURNS:
//   - DescribeSpansResponse: The return type of the DescribeSpans interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeSpans(request *DescribeSpansRequest) (*DescribeSpansResponse, error) {
	result := &DescribeSpansResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeSpansUri(util.StringValue(request.Action))).
		WithQueryParamFilter("action", "DescribeSpans").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeTopology
//
// PARAMS:
//   - request: the arguments to DescribeTopology
//
// RETURNS:
//   - DescribeTopologyResponse: The return type of the DescribeTopology interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeTopology(request *DescribeTopologyRequest) (*DescribeTopologyResponse, error) {
	result := &DescribeTopologyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeTopologyUri(util.StringValue(request.Action))).
		WithQueryParamFilter("action", "DescribeTopology").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeTrace
//
// PARAMS:
//   - request: the arguments to DescribeTrace
//
// RETURNS:
//   - DescribeTraceResponse: The return type of the DescribeTrace interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeTrace(request *DescribeTraceRequest) (*DescribeTraceResponse, error) {
	result := &DescribeTraceResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeTraceUri(util.StringValue(request.Action))).
		WithQueryParamFilter("action", "DescribeTrace").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeTraceMetricData
//
// PARAMS:
//   - request: the arguments to DescribeTraceMetricData
//
// RETURNS:
//   - DescribeTraceMetricDataResponse: The return type of the DescribeTraceMetricData interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeTraceMetricData(request *DescribeTraceMetricDataRequest) (*DescribeTraceMetricDataResponse, error) {
	result := &DescribeTraceMetricDataResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeTraceMetricDataUri(util.StringValue(request.Action))).
		WithQueryParamFilter("action", "DescribeTraceMetricData").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeTrajectories
//
// PARAMS:
//   - request: the arguments to DescribeTrajectories
//
// RETURNS:
//   - DescribeTrajectoriesResponse: The return type of the DescribeTrajectories interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeTrajectories(request *DescribeTrajectoriesRequest) (*DescribeTrajectoriesResponse, error) {
	result := &DescribeTrajectoriesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeTrajectoriesUri()).
		WithQueryParamFilter("action", "DescribeTrajectories").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeTrajectory
//
// PARAMS:
//   - request: the arguments to DescribeTrajectory
//
// RETURNS:
//   - DescribeTrajectoryResponse: The return type of the DescribeTrajectory interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeTrajectory(request *DescribeTrajectoryRequest) (*DescribeTrajectoryResponse, error) {
	result := &DescribeTrajectoryResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeTrajectoryUri()).
		WithQueryParamFilter("action", "DescribeTrajectory").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeTrajectoryPipeline
//
// PARAMS:
//   - request: the arguments to DescribeTrajectoryPipeline
//
// RETURNS:
//   - DescribeTrajectoryPipelineResponse: The return type of the DescribeTrajectoryPipeline interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeTrajectoryPipeline() (*DescribeTrajectoryPipelineResponse, error) {
	result := &DescribeTrajectoryPipelineResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeTrajectoryPipelineUri()).
		WithQueryParamFilter("action", "DescribeTrajectoryPipeline").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ExportAnnotationQueueItems
//
// PARAMS:
//   - request: the arguments to ExportAnnotationQueueItems
//
// RETURNS:
//   - ExportAnnotationQueueItemsResponse: The return type of the ExportAnnotationQueueItems interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ExportAnnotationQueueItems(request *ExportAnnotationQueueItemsRequest) (*ExportAnnotationQueueItemsResponse, error) {
	result := &ExportAnnotationQueueItemsResponse{}
	var streamResp bce.StreamResponse
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getExportAnnotationQueueItemsUri()).
		WithQueryParamFilter("action", "ExportAnnotationQueueItems").
		WithBody(request).
		WithStreamResult(&streamResp).
		Do()
	if err != nil {
		return nil, err
	}
	result.ObjectContent = streamResp.Body
	return result, nil
}

// ExportCompareExperimentResults
//
// PARAMS:
//   - request: the arguments to ExportCompareExperimentResults
//
// RETURNS:
//   - ExportCompareExperimentResultsResponse: The return type of the ExportCompareExperimentResults interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ExportCompareExperimentResults(request *ExportCompareExperimentResultsRequest) (*ExportCompareExperimentResultsResponse, error) {
	result := &ExportCompareExperimentResultsResponse{}
	var streamResp bce.StreamResponse
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getExportCompareExperimentResultsUri()).
		WithQueryParamFilter("action", "ExportCompareExperimentResults").
		WithBody(request).
		WithStreamResult(&streamResp).
		Do()
	if err != nil {
		return nil, err
	}
	result.ObjectContent = streamResp.Body
	return result, nil
}

// ExportDatasetRecords
//
// PARAMS:
//   - request: the arguments to ExportDatasetRecords
//
// RETURNS:
//   - ExportDatasetRecordsResponse: The return type of the ExportDatasetRecords interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ExportDatasetRecords(request *ExportDatasetRecordsRequest) (*ExportDatasetRecordsResponse, error) {
	result := &ExportDatasetRecordsResponse{}
	var streamResp bce.StreamResponse
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getExportDatasetRecordsUri()).
		WithQueryParamFilter("action", "ExportDatasetRecords").
		WithBody(request).
		WithStreamResult(&streamResp).
		Do()
	if err != nil {
		return nil, err
	}
	result.ObjectContent = streamResp.Body
	return result, nil
}

// ExportExperimentResults
//
// PARAMS:
//   - request: the arguments to ExportExperimentResults
//
// RETURNS:
//   - ExportExperimentResultsResponse: The return type of the ExportExperimentResults interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ExportExperimentResults(request *ExportExperimentResultsRequest) (*ExportExperimentResultsResponse, error) {
	result := &ExportExperimentResultsResponse{}
	var streamResp bce.StreamResponse
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getExportExperimentResultsUri()).
		WithQueryParamFilter("action", "ExportExperimentResults").
		WithBody(request).
		WithStreamResult(&streamResp).
		Do()
	if err != nil {
		return nil, err
	}
	result.ObjectContent = streamResp.Body
	return result, nil
}

// ExportTrajectories
//
// PARAMS:
//   - request: the arguments to ExportTrajectories
//
// RETURNS:
//   - ExportTrajectoriesResponse: The return type of the ExportTrajectories interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ExportTrajectories(request *ExportTrajectoriesRequest) (*ExportTrajectoriesResponse, error) {
	result := &ExportTrajectoriesResponse{}
	var streamResp bce.StreamResponse
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getExportTrajectoriesUri()).
		WithQueryParamFilter("action", "ExportTrajectories").
		WithBody(request).
		WithStreamResult(&streamResp).
		Do()
	if err != nil {
		return nil, err
	}
	result.ObjectContent = streamResp.Body
	return result, nil
}

// PreviewDatasetRecords
//
// PARAMS:
//   - request: the arguments to PreviewDatasetRecords
//
// RETURNS:
//   - PreviewDatasetRecordsResponse: The return type of the PreviewDatasetRecords interface.
//   - error: nil if success otherwise the specific error
func (c *Client) PreviewDatasetRecords(request *PreviewDatasetRecordsRequest) (*PreviewDatasetRecordsResponse, error) {
	result := &PreviewDatasetRecordsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getPreviewDatasetRecordsUri()).
		WithQueryParamFilter("action", "PreviewDatasetRecords").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// SaveAnnotation
//
// PARAMS:
//   - request: the arguments to SaveAnnotation
//
// RETURNS:
//   - SaveAnnotationResponse: The return type of the SaveAnnotation interface.
//   - error: nil if success otherwise the specific error
func (c *Client) SaveAnnotation(request *SaveAnnotationRequest) (*SaveAnnotationResponse, error) {
	result := &SaveAnnotationResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getSaveAnnotationUri()).
		WithQueryParamFilter("action", "SaveAnnotation").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateAgentApi
//
// PARAMS:
//   - request: the arguments to UpdateAgentApi
//
// RETURNS:
//   - UpdateAgentApiResponse: The return type of the UpdateAgentApi interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateAgentApi(request *UpdateAgentApiRequest) (*UpdateAgentApiResponse, error) {
	result := &UpdateAgentApiResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdateAgentApiUri()).
		WithQueryParamFilter("action", "UpdateAgentApi").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateAnnotationQueue
//
// PARAMS:
//   - request: the arguments to UpdateAnnotationQueue
//
// RETURNS:
//   - UpdateAnnotationQueueResponse: The return type of the UpdateAnnotationQueue interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateAnnotationQueue(request *UpdateAnnotationQueueRequest) (*UpdateAnnotationQueueResponse, error) {
	result := &UpdateAnnotationQueueResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdateAnnotationQueueUri()).
		WithQueryParamFilter("action", "UpdateAnnotationQueue").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateDataset
//
// PARAMS:
//   - request: the arguments to UpdateDataset
//
// RETURNS:
//   - UpdateDatasetResponse: The return type of the UpdateDataset interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateDataset(request *UpdateDatasetRequest) (*UpdateDatasetResponse, error) {
	result := &UpdateDatasetResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdateDatasetUri()).
		WithQueryParamFilter("action", "UpdateDataset").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateDatasetRecords
//
// PARAMS:
//   - request: the arguments to UpdateDatasetRecords
//
// RETURNS:
//   - UpdateDatasetRecordsResponse: The return type of the UpdateDatasetRecords interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateDatasetRecords(request *UpdateDatasetRecordsRequest) (*UpdateDatasetRecordsResponse, error) {
	result := &UpdateDatasetRecordsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdateDatasetRecordsUri()).
		WithQueryParamFilter("action", "UpdateDatasetRecords").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateEvaluationLLMApi
//
// PARAMS:
//   - request: the arguments to UpdateEvaluationLLMApi
//
// RETURNS:
//   - UpdateEvaluationLLMApiResponse: The return type of the UpdateEvaluationLLMApi interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateEvaluationLLMApi(request *UpdateEvaluationLLMApiRequest) (*UpdateEvaluationLLMApiResponse, error) {
	result := &UpdateEvaluationLLMApiResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdateEvaluationLLMApiUri()).
		WithQueryParamFilter("action", "UpdateEvaluationLLMApi").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateEvaluationRunStatus
//
// PARAMS:
//   - request: the arguments to UpdateEvaluationRunStatus
//
// RETURNS:
//   - UpdateEvaluationRunStatusResponse: The return type of the UpdateEvaluationRunStatus interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateEvaluationRunStatus(request *UpdateEvaluationRunStatusRequest) (*UpdateEvaluationRunStatusResponse, error) {
	result := &UpdateEvaluationRunStatusResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdateEvaluationRunStatusUri()).
		WithQueryParamFilter("action", "UpdateEvaluationRunStatus").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateEvaluationStrategy
//
// PARAMS:
//   - request: the arguments to UpdateEvaluationStrategy
//
// RETURNS:
//   - UpdateEvaluationStrategyResponse: The return type of the UpdateEvaluationStrategy interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateEvaluationStrategy(request *UpdateEvaluationStrategyRequest) (*UpdateEvaluationStrategyResponse, error) {
	result := &UpdateEvaluationStrategyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdateEvaluationStrategyUri()).
		WithQueryParamFilter("action", "UpdateEvaluationStrategy").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateEvaluator
//
// PARAMS:
//   - request: the arguments to UpdateEvaluator
//
// RETURNS:
//   - UpdateEvaluatorResponse: The return type of the UpdateEvaluator interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateEvaluator(request *UpdateEvaluatorRequest) (*UpdateEvaluatorResponse, error) {
	result := &UpdateEvaluatorResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdateEvaluatorUri()).
		WithQueryParamFilter("action", "UpdateEvaluator").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateExperimentRun
//
// PARAMS:
//   - request: the arguments to UpdateExperimentRun
//
// RETURNS:
//   - UpdateExperimentRunResponse: The return type of the UpdateExperimentRun interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateExperimentRun(request *UpdateExperimentRunRequest) (*UpdateExperimentRunResponse, error) {
	result := &UpdateExperimentRunResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdateExperimentRunUri()).
		WithQueryParamFilter("action", "UpdateExperimentRun").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateExperimentRunStatisticsDelta
//
// PARAMS:
//   - request: the arguments to UpdateExperimentRunStatisticsDelta
//
// RETURNS:
//   - UpdateExperimentRunStatisticsDeltaResponse: The return type of the UpdateExperimentRunStatisticsDelta interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateExperimentRunStatisticsDelta(request *UpdateExperimentRunStatisticsDeltaRequest) (*UpdateExperimentRunStatisticsDeltaResponse, error) {
	result := &UpdateExperimentRunStatisticsDeltaResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdateExperimentRunStatisticsDeltaUri()).
		WithQueryParamFilter("action", "UpdateExperimentRunStatisticsDelta").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateExperimentStrategy
//
// PARAMS:
//   - request: the arguments to UpdateExperimentStrategy
//
// RETURNS:
//   - UpdateExperimentStrategyResponse: The return type of the UpdateExperimentStrategy interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateExperimentStrategy(request *UpdateExperimentStrategyRequest) (*UpdateExperimentStrategyResponse, error) {
	result := &UpdateExperimentStrategyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdateExperimentStrategyUri()).
		WithQueryParamFilter("action", "UpdateExperimentStrategy").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdatePipelineState
//
// PARAMS:
//   - request: the arguments to UpdatePipelineState
//
// RETURNS:
//   - UpdatePipelineStateResponse: The return type of the UpdatePipelineState interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdatePipelineState(request *UpdatePipelineStateRequest) (*UpdatePipelineStateResponse, error) {
	result := &UpdatePipelineStateResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdatePipelineStateUri()).
		WithQueryParamFilter("action", "UpdatePipelineState").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateScoreConfig
//
// PARAMS:
//   - request: the arguments to UpdateScoreConfig
//
// RETURNS:
//   - UpdateScoreConfigResponse: The return type of the UpdateScoreConfig interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateScoreConfig(request *UpdateScoreConfigRequest) (*UpdateScoreConfigResponse, error) {
	result := &UpdateScoreConfigResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdateScoreConfigUri()).
		WithQueryParamFilter("action", "UpdateScoreConfig").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateServiceConfig
//
// PARAMS:
//   - request: the arguments to UpdateServiceConfig
//
// RETURNS:
//   - UpdateServiceConfigResponse: The return type of the UpdateServiceConfig interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateServiceConfig(request *UpdateServiceConfigRequest) (*UpdateServiceConfigResponse, error) {
	result := &UpdateServiceConfigResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdateServiceConfigUri()).
		WithQueryParamFilter("action", "UpdateServiceConfig").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateSkill
//
// PARAMS:
//   - request: the arguments to UpdateSkill
//
// RETURNS:
//   - UpdateSkillResponse: The return type of the UpdateSkill interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateSkill(request *UpdateSkillRequest) (*UpdateSkillResponse, error) {
	if request == nil {
		return nil, fmt.Errorf("apm: UpdateSkill request is required")
	}
	result := &UpdateSkillResponse{}
	err := c.uploadSkill(getUpdateSkillUri(), "UpdateSkill", "id", request.Id, request.Description, request.File, result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateTrajectoryPipelineState
//
// PARAMS:
//   - request: the arguments to UpdateTrajectoryPipelineState
//
// RETURNS:
//   - UpdateTrajectoryPipelineStateResponse: The return type of the UpdateTrajectoryPipelineState interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateTrajectoryPipelineState(request *UpdateTrajectoryPipelineStateRequest) (*UpdateTrajectoryPipelineStateResponse, error) {
	result := &UpdateTrajectoryPipelineStateResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdateTrajectoryPipelineStateUri()).
		WithQueryParamFilter("action", "UpdateTrajectoryPipelineState").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ValidateEvaluationLLMApi
//
// PARAMS:
//   - request: the arguments to ValidateEvaluationLLMApi
//
// RETURNS:
//   - ValidateEvaluationLLMApiResponse: The return type of the ValidateEvaluationLLMApi interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ValidateEvaluationLLMApi(request *ValidateEvaluationLLMApiRequest) (*ValidateEvaluationLLMApiResponse, error) {
	result := &ValidateEvaluationLLMApiResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getValidateEvaluationLLMApiUri()).
		WithQueryParamFilter("action", "ValidateEvaluationLLMApi").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}
