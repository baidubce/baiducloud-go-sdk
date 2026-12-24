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

// CreateEventSourceMapping
//
// PARAMS:
//   - request: the arguments to CreateEventSourceMapping
//
// RETURNS:
//   - CreateEventSourceMappingResponse: The return type of the CreateEventSourceMapping interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateEventSourceMapping(request *CreateEventSourceMappingRequest) (*CreateEventSourceMappingResponse, error) {
	result := &CreateEventSourceMappingResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateEventSourceMappingUri()).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateFlow
//
// PARAMS:
//   - request: the arguments to CreateFlow
//
// RETURNS:
//   - CreateFlowResponse: The return type of the CreateFlow interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateFlow(request *CreateFlowRequest) (*CreateFlowResponse, error) {
	result := &CreateFlowResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateFlowUri()).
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
//   - CreateFunctionResponse: The return type of the CreateFunction interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateFunction(request *CreateFunctionRequest) (*CreateFunctionResponse, error) {
	result := &CreateFunctionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateFunctionUri()).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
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

// DeleteAlias
//
// PARAMS:
//   - request: the arguments to DeleteAlias
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteAlias(request *DeleteAliasRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteAliasUri(util.StringValue(request.FunctionName), util.StringValue(request.AliasName))).
		Do()
}

// DeleteEventSourceMapping
//
// PARAMS:
//   - request: the arguments to DeleteEventSourceMapping
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteEventSourceMapping(request *DeleteEventSourceMappingRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteEventSourceMappingUri(util.StringValue(request.UUID))).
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

// GetAlias
//
// PARAMS:
//   - request: the arguments to GetAlias
//
// RETURNS:
//   - GetAliasResponse: The return type of the GetAlias interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetAlias(request *GetAliasRequest) (*GetAliasResponse, error) {
	result := &GetAliasResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetAliasUri(util.StringValue(request.FunctionName), util.StringValue(request.AliasName))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetEventSourceMapping
//
// PARAMS:
//   - request: the arguments to GetEventSourceMapping
//
// RETURNS:
//   - GetEventSourceMappingResponse: The return type of the GetEventSourceMapping interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetEventSourceMapping(request *GetEventSourceMappingRequest) (*GetEventSourceMappingResponse, error) {
	result := &GetEventSourceMappingResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetEventSourceMappingUri(util.StringValue(request.UUID))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetExecutionHistory
//
// PARAMS:
//   - request: the arguments to GetExecutionHistory
//
// RETURNS:
//   - GetExecutionHistoryResponse: The return type of the GetExecutionHistory interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetExecutionHistory(request *GetExecutionHistoryRequest) (*GetExecutionHistoryResponse, error) {
	result := &GetExecutionHistoryResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetExecutionHistoryUri()).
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

// GetFunction
//
// PARAMS:
//   - request: the arguments to GetFunction
//
// RETURNS:
//   - GetFunctionResponse: The return type of the GetFunction interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetFunction(request *GetFunctionRequest) (*GetFunctionResponse, error) {
	result := &GetFunctionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetFunctionUri(util.StringValue(request.FunctionName))).
		WithQueryParamFilter("Qualifier", util.StringValue(request.Qualifier)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetFunctionConfiguration
//
// PARAMS:
//   - request: the arguments to GetFunctionConfiguration
//
// RETURNS:
//   - GetFunctionConfigurationResponse: The return type of the GetFunctionConfiguration interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetFunctionConfiguration(request *GetFunctionConfigurationRequest) (*GetFunctionConfigurationResponse, error) {
	result := &GetFunctionConfigurationResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetFunctionConfigurationUri(util.StringValue(request.FunctionName))).
		WithQueryParamFilter("Qualifier", util.StringValue(request.Qualifier)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Invocations
//
// PARAMS:
//   - request: the arguments to Invocations
//
// RETURNS:
//   - InvocationsResponse: The return type of the Invocations interface.
//   - error: nil if success otherwise the specific error
func (c *Client) Invocations(request *InvocationsRequest) (*InvocationsResponse, error) {
	result := &InvocationsResponse{}
	var streamResp bce.StreamResponse
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getInvocationsUri(util.StringValue(request.FunctionName))).
		WithQueryParamFilter("InvocationType", util.StringValue(request.InvocationType)).
		WithQueryParamFilter("LogType", util.StringValue(request.LogType)).
		WithQueryParamFilter("Qualifier", util.StringValue(request.Qualifier)).
		WithStreamField(request.Body).
		WithStreamResult(&streamResp).
		Do()
	if err != nil {
		return nil, err
	}
	result.ObjectContent = streamResp.Body
	return result, nil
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
		WithQueryParamFilter("Marker", util.StringValue(request.Marker)).
		WithQueryParamFilter("MaxItems", util.Int32Value(request.MaxItems)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ListEventSourceMappings
//
// PARAMS:
//   - request: the arguments to ListEventSourceMappings
//
// RETURNS:
//   - ListEventSourceMappingsResponse: The return type of the ListEventSourceMappings interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ListEventSourceMappings(request *ListEventSourceMappingsRequest) (*ListEventSourceMappingsResponse, error) {
	result := &ListEventSourceMappingsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getListEventSourceMappingsUri()).
		WithQueryParamFilter("FunctionName", util.StringValue(request.FunctionName)).
		WithQueryParamFilter("Marker", util.StringValue(request.Marker)).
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

// ListFlow
//
// PARAMS:
//   - request: the arguments to ListFlow
//
// RETURNS:
//   - ListFlowResponse: The return type of the ListFlow interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ListFlow() (*ListFlowResponse, error) {
	result := &ListFlowResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getListFlowUri()).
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
		WithQueryParamFilter("Marker", util.StringValue(request.Marker)).
		WithQueryParamFilter("MaxItems", util.Int32Value(request.MaxItems)).
		WithQueryParamFilter("page", util.Int32Value(request.Page)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithQueryParamFilter("searchFN", util.StringValue(request.SearchFN)).
		WithQueryParamFilter("runtime", util.StringValue(request.Runtime)).
		WithQueryParamFilter("serviceName", util.StringValue(request.ServiceName)).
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
		WithQueryParamFilter("ScopeType", util.StringValue(request.ScopeType)).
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
		WithQueryParamFilter("Marker", util.StringValue(request.Marker)).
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

// SetReservedConcurrency
//
// PARAMS:
//   - request: the arguments to SetReservedConcurrency
//
// RETURNS:
//   - SetReservedConcurrencyResponse: The return type of the SetReservedConcurrency interface.
//   - error: nil if success otherwise the specific error
func (c *Client) SetReservedConcurrency(request *SetReservedConcurrencyRequest) (*SetReservedConcurrencyResponse, error) {
	result := &SetReservedConcurrencyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getSetReservedConcurrencyUri(util.StringValue(request.FunctionName))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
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

// UpdateAlias
//
// PARAMS:
//   - request: the arguments to UpdateAlias
//
// RETURNS:
//   - UpdateAliasResponse: The return type of the UpdateAlias interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateAlias(request *UpdateAliasRequest) (*UpdateAliasResponse, error) {
	result := &UpdateAliasResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateAliasUri(util.StringValue(request.FunctionName), util.StringValue(request.AliasName))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateEventSourceMapping
//
// PARAMS:
//   - request: the arguments to UpdateEventSourceMapping
//
// RETURNS:
//   - UpdateEventSourceMappingResponse: The return type of the UpdateEventSourceMapping interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateEventSourceMapping(request *UpdateEventSourceMappingRequest) (*UpdateEventSourceMappingResponse, error) {
	result := &UpdateEventSourceMappingResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateEventSourceMappingUri(util.StringValue(request.UUID))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateFlow
//
// PARAMS:
//   - request: the arguments to UpdateFlow
//
// RETURNS:
//   - UpdateFlowResponse: The return type of the UpdateFlow interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateFlow(request *UpdateFlowRequest) (*UpdateFlowResponse, error) {
	result := &UpdateFlowResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateFlowUri()).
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
//   - UpdateFunctionCodeResponse: The return type of the UpdateFunctionCode interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateFunctionCode(request *UpdateFunctionCodeRequest) (*UpdateFunctionCodeResponse, error) {
	result := &UpdateFunctionCodeResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateFunctionCodeUri(util.StringValue(request.FunctionName))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateFunctionConfig
//
// PARAMS:
//   - request: the arguments to UpdateFunctionConfig
//
// RETURNS:
//   - UpdateFunctionConfigResponse: The return type of the UpdateFunctionConfig interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateFunctionConfig(request *UpdateFunctionConfigRequest) (*UpdateFunctionConfigResponse, error) {
	result := &UpdateFunctionConfigResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateFunctionConfigUri(util.StringValue(request.FunctionName))).
		WithQueryParamFilter("Qualifier", util.StringValue(request.Qualifier)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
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
