package cfc

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
	"github.com/baidubce/baiducloud-go-sdk/core/http"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
)

const ()

// CreateAlias
//
// PARAMS:
//   - request: the arguments to CreateAlias
//
// RETURNS:
//   - CreateAliasResponse: The return type of the CreateAlias interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateAlias(request *CreateAliasRequest) (*CreateAliasResponse, error) {
	result := &CreateAliasResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateAliasUri(util.StringValue(request.FunctionName))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateFunction
//
// PARAMS:
//   - request: the arguments to CreateFunction
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) CreateFunction(request *CreateFunctionRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateFunctionUri()).
		WithBody(request).
		Do()
}

// CreateTrigger
//
// PARAMS:
//   - request: the arguments to CreateTrigger
//
// RETURNS:
//   - CreateTriggerResponse: The return type of the CreateTrigger interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateTrigger(request *CreateTriggerRequest) (*CreateTriggerResponse, error) {
	result := &CreateTriggerResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateTriggerUri()).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateWorkflowCreateFlow
//
// PARAMS:
//   - request: the arguments to CreateWorkflowCreateFlow
//
// RETURNS:
//   - CreateWorkflowCreateFlowResponse: The return type of the CreateWorkflowCreateFlow interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateWorkflowCreateFlow(request *CreateWorkflowCreateFlowRequest) (*CreateWorkflowCreateFlowResponse, error) {
	result := &CreateWorkflowCreateFlowResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateWorkflowCreateFlowUri()).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteAliasInformation
//
// PARAMS:
//   - request: the arguments to DeleteAliasInformation
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteAliasInformation(request *DeleteAliasInformationRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteAliasInformationUri(util.StringValue(request.FunctionName), util.StringValue(request.AliasName))).
		Do()
}

// DeleteFunction
//
// PARAMS:
//   - request: the arguments to DeleteFunction
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteFunction(request *DeleteFunctionRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteFunctionUri(util.StringValue(request.FunctionName))).
		WithQueryParamFilter("Qualifier", util.StringValue(request.Qualifier)).
		Do()
}

// DeleteReservedConcurrency
//
// PARAMS:
//   - request: the arguments to DeleteReservedConcurrency
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteReservedConcurrency(request *DeleteReservedConcurrencyRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteReservedConcurrencyUri(util.StringValue(request.FunctionName))).
		Do()
}

// DeleteTrigger
//
// PARAMS:
//   - request: the arguments to DeleteTrigger
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteTrigger(request *DeleteTriggerRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteTriggerUri()).
		WithQueryParamFilter("Target", util.StringValue(request.Target)).
		WithQueryParamFilter("Source", util.StringValue(request.Source)).
		WithQueryParamFilter("RelationId", util.StringValue(request.RelationId)).
		Do()
}

// DeleteWorkflow
//
// PARAMS:
//   - request: the arguments to DeleteWorkflow
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteWorkflow(request *DeleteWorkflowRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteWorkflowUri()).
		WithQueryParamFilter("flowName", util.StringValue(request.FlowName)).
		Do()
}

// DescribeExecution
//
// PARAMS:
//   - request: the arguments to DescribeExecution
//
// RETURNS:
//   - DescribeExecutionResponse: The return type of the DescribeExecution interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeExecution(request *DescribeExecutionRequest) (*DescribeExecutionResponse, error) {
	result := &DescribeExecutionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeExecutionUri()).
		WithQueryParamFilter("flowName", util.StringValue(request.FlowName)).
		WithQueryParamFilter("executionName", util.StringValue(request.ExecutionName)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeFlow
//
// PARAMS:
//   - request: the arguments to DescribeFlow
//
// RETURNS:
//   - DescribeFlowResponse: The return type of the DescribeFlow interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeFlow(request *DescribeFlowRequest) (*DescribeFlowResponse, error) {
	result := &DescribeFlowResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getDescribeFlowUri()).
		WithQueryParamFilter("flowName", util.StringValue(request.FlowName)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// FunctionCallInterface
//
// PARAMS:
//   - request: the arguments to FunctionCallInterface
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) FunctionCallInterface(request *FunctionCallInterfaceRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getFunctionCallInterfaceUri(util.StringValue(request.FunctionName))).
		WithQueryParamFilter("InvocationType", util.StringValue(request.InvocationType)).
		WithQueryParamFilter("LogType", util.StringValue(request.LogType)).
		WithQueryParamFilter("Qualifier", util.StringValue(request.Qualifier)).
		Do()
}

// GetAliasInformation
//
// PARAMS:
//   - request: the arguments to GetAliasInformation
//
// RETURNS:
//   - GetAliasInformationResponse: The return type of the GetAliasInformation interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetAliasInformation(request *GetAliasInformationRequest) (*GetAliasInformationResponse, error) {
	result := &GetAliasInformationResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetAliasInformationUri(util.StringValue(request.AliasName), util.StringValue(request.FunctionName))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetFunction
//
// PARAMS:
//   - request: the arguments to GetFunction
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) GetFunction(request *GetFunctionRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetFunctionUri(util.StringValue(request.FunctionName))).
		WithQueryParamFilter("Qualifier", util.StringValue(request.Qualifier)).
		Do()
}

// GetFunctionConfiguration
//
// PARAMS:
//   - request: the arguments to GetFunctionConfiguration
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) GetFunctionConfiguration(request *GetFunctionConfigurationRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetFunctionConfigurationUri(util.StringValue(request.FunctionName))).
		WithQueryParamFilter("Qualifier", util.StringValue(request.Qualifier)).
		Do()
}

// ListAliases
//
// PARAMS:
//   - request: the arguments to ListAliases
//
// RETURNS:
//   - ListAliasesResponse: The return type of the ListAliases interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ListAliases(request *ListAliasesRequest) (*ListAliasesResponse, error) {
	result := &ListAliasesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getListAliasesUri(util.StringValue(request.FunctionName))).
		WithQueryParamFilter("FunctionVersion", util.StringValue(request.FunctionVersion)).
		WithQueryParamFilter("Marker", util.Int32Value(request.Marker)).
		WithQueryParamFilter("MaxItems", util.Int32Value(request.MaxItems)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ListExecutions
//
// PARAMS:
//   - request: the arguments to ListExecutions
//
// RETURNS:
//   - ListExecutionsResponse: The return type of the ListExecutions interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ListExecutions(request *ListExecutionsRequest) (*ListExecutionsResponse, error) {
	result := &ListExecutionsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getListExecutionsUri()).
		WithQueryParamFilter("flowName", util.StringValue(request.FlowName)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ListFunctions
//
// PARAMS:
//   - request: the arguments to ListFunctions
//
// RETURNS:
//   - ListFunctionsResponse: The return type of the ListFunctions interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ListFunctions(request *ListFunctionsRequest) (*ListFunctionsResponse, error) {
	result := &ListFunctionsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getListFunctionsUri()).
		WithQueryParamFilter("FunctionVersion", util.StringValue(request.FunctionVersion)).
		WithQueryParamFilter("Marker", util.Int32Value(request.Marker)).
		WithQueryParamFilter("MaxItems", util.Int32Value(request.MaxItems)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ListTriggers
//
// PARAMS:
//   - request: the arguments to ListTriggers
//
// RETURNS:
//   - ListTriggersResponse: The return type of the ListTriggers interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ListTriggers(request *ListTriggersRequest) (*ListTriggersResponse, error) {
	result := &ListTriggersResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getListTriggersUri()).
		WithQueryParamFilter("FunctionBrn", util.StringValue(request.FunctionBrn)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ListVersionsByFunction
//
// PARAMS:
//   - request: the arguments to ListVersionsByFunction
//
// RETURNS:
//   - ListVersionsByFunctionResponse: The return type of the ListVersionsByFunction interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ListVersionsByFunction(request *ListVersionsByFunctionRequest) (*ListVersionsByFunctionResponse, error) {
	result := &ListVersionsByFunctionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getListVersionsByFunctionUri(util.StringValue(request.FunctionName))).
		WithQueryParamFilter("Marker", util.Int32Value(request.Marker)).
		WithQueryParamFilter("MaxItems", util.Int32Value(request.MaxItems)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// PublishVersion
//
// PARAMS:
//   - request: the arguments to PublishVersion
//
// RETURNS:
//   - PublishVersionResponse: The return type of the PublishVersion interface.
//   - error: nil if success otherwise the specific error
func (c *Client) PublishVersion(request *PublishVersionRequest) (*PublishVersionResponse, error) {
	result := &PublishVersionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getPublishVersionUri(util.StringValue(request.FunctionName))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// RetrieveExecutionHistory
//
// PARAMS:
//   - request: the arguments to RetrieveExecutionHistory
//
// RETURNS:
//   - RetrieveExecutionHistoryResponse: The return type of the RetrieveExecutionHistory interface.
//   - error: nil if success otherwise the specific error
func (c *Client) RetrieveExecutionHistory(request *RetrieveExecutionHistoryRequest) (*RetrieveExecutionHistoryResponse, error) {
	result := &RetrieveExecutionHistoryResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getRetrieveExecutionHistoryUri()).
		WithQueryParamFilter("flowName", util.StringValue(request.FlowName)).
		WithQueryParamFilter("executionName", util.StringValue(request.ExecutionName)).
		WithQueryParamFilter("limit", util.Int32Value(request.Limit)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// SetReservedConcurrency
//
// PARAMS:
//   - request: the arguments to SetReservedConcurrency
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) SetReservedConcurrency(request *SetReservedConcurrencyRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getSetReservedConcurrencyUri(util.StringValue(request.FunctionName))).
		WithBody(request).
		Do()
}

// StartExecution
//
// PARAMS:
//   - request: the arguments to StartExecution
//
// RETURNS:
//   - StartExecutionResponse: The return type of the StartExecution interface.
//   - error: nil if success otherwise the specific error
func (c *Client) StartExecution(request *StartExecutionRequest) (*StartExecutionResponse, error) {
	result := &StartExecutionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getStartExecutionUri()).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// StopExecution
//
// PARAMS:
//   - request: the arguments to StopExecution
//
// RETURNS:
//   - StopExecutionResponse: The return type of the StopExecution interface.
//   - error: nil if success otherwise the specific error
func (c *Client) StopExecution(request *StopExecutionRequest) (*StopExecutionResponse, error) {
	result := &StopExecutionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getStopExecutionUri()).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateAliasInformation
//
// PARAMS:
//   - request: the arguments to UpdateAliasInformation
//
// RETURNS:
//   - UpdateAliasInformationResponse: The return type of the UpdateAliasInformation interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateAliasInformation(request *UpdateAliasInformationRequest) (*UpdateAliasInformationResponse, error) {
	result := &UpdateAliasInformationResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateAliasInformationUri(util.StringValue(request.FunctionName), util.StringValue(request.AliasName))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateFunctionCode
//
// PARAMS:
//   - request: the arguments to UpdateFunctionCode
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) UpdateFunctionCode(request *UpdateFunctionCodeRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateFunctionCodeUri(util.StringValue(request.FunctionName))).
		WithBody(request).
		Do()
}

// UpdateFunctionConfig
//
// PARAMS:
//   - request: the arguments to UpdateFunctionConfig
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) UpdateFunctionConfig(request *UpdateFunctionConfigRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateFunctionConfigUri(util.StringValue(request.FunctionName))).
		WithBody(request).
		Do()
}

// UpdateTrigger
//
// PARAMS:
//   - request: the arguments to UpdateTrigger
//
// RETURNS:
//   - UpdateTriggerResponse: The return type of the UpdateTrigger interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateTrigger(request *UpdateTriggerRequest) (*UpdateTriggerResponse, error) {
	result := &UpdateTriggerResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateTriggerUri()).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateWorkflow
//
// PARAMS:
//   - request: the arguments to UpdateWorkflow
//
// RETURNS:
//   - UpdateWorkflowResponse: The return type of the UpdateWorkflow interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateWorkflow(request *UpdateWorkflowRequest) (*UpdateWorkflowResponse, error) {
	result := &UpdateWorkflowResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateWorkflowUri()).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// WorkflowListListflow
//
// PARAMS:
//   - request: the arguments to WorkflowListListflow
//
// RETURNS:
//   - WorkflowListListflowResponse: The return type of the WorkflowListListflow interface.
//   - error: nil if success otherwise the specific error
func (c *Client) WorkflowListListflow() (*WorkflowListListflowResponse, error) {
	result := &WorkflowListListflowResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getWorkflowListListflowUri()).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}
