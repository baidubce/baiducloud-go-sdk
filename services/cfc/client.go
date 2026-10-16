package cfc

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
)

const (
	DEFAULT_ENDPOINT = "cfc." + bce.DEFAULT_REGION + ".baidubce.com"

	CONSTANT_V1 = "v1"

	CONSTANT_RELATION = "relation"

	CONSTANT_FUNCTIONS = "functions"

	CONSTANT_CONFIGURATION = "configuration"

	CONSTANT_EXECUTION = "execution"

	CONSTANT_START = "start"

	CONSTANT_ALIASES = "aliases"

	CONSTANT_FLOW = "flow"

	CONSTANT_FLOWS = "flows"

	CONSTANT_CONCURRENCY = "concurrency"

	CONSTANT_VERSIONS = "versions"

	CONSTANT_STOP = "stop"

	CONSTANT_EXECUTIONS = "executions"

	CONSTANT_CODE = "code"

	CONSTANT_HISTORY = "history"

	CONSTANT_INVOCATIONS = "invocations"

	CONSTANT_EVENT_SOURCE_MAPPINGS = "event-source-mappings"
)

func getEventSourceMappingsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_EVENT_SOURCE_MAPPINGS
}
func getEventSourceMappingUri(UUID string) string {
	return getEventSourceMappingsUri() + bce.URI_PREFIX + UUID
}

// Client of cfc service is a kind of BceClient, so derived from BceClient
type Client struct {
	*bce.BceClient
}

func NewClient(ak, sk, endPoint string) (*Client, error) {
	if len(endPoint) == 0 {
		endPoint = DEFAULT_ENDPOINT
	}
	client, err := bce.NewBceClientWithAkSk(ak, sk, endPoint)
	if err != nil {
		return nil, err
	}
	return &Client{client}, nil
}

func getCreateAliasUri(FunctionName string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FUNCTIONS + bce.URI_PREFIX + FunctionName + bce.URI_PREFIX + CONSTANT_ALIASES
}
func getCreateFunctionUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FUNCTIONS
}
func getCreateTriggerUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_RELATION
}
func getCreateFlowUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FLOW
}
func getDeleteAliasUri(FunctionName string, AliasName string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FUNCTIONS + bce.URI_PREFIX + FunctionName + bce.URI_PREFIX + CONSTANT_ALIASES + bce.URI_PREFIX + AliasName
}
func getDeleteFunctionUri(FunctionName string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FUNCTIONS + bce.URI_PREFIX + FunctionName
}
func getDeleteReservedConcurrencyUri(FunctionName string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FUNCTIONS + bce.URI_PREFIX + FunctionName + bce.URI_PREFIX + CONSTANT_CONCURRENCY
}
func getDeleteTriggerUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_RELATION
}
func getDeleteWorkflowUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FLOW
}
func getDescribeExecutionUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_EXECUTION
}
func getDescribeFlowUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FLOW
}
func getInvocationsUri(FunctionName string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FUNCTIONS + bce.URI_PREFIX + FunctionName + bce.URI_PREFIX + CONSTANT_INVOCATIONS
}
func getGetAliasUri(AliasName string, FunctionName string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FUNCTIONS + bce.URI_PREFIX + FunctionName + bce.URI_PREFIX + CONSTANT_ALIASES + bce.URI_PREFIX + AliasName
}
func getGetFunctionUri(FunctionName string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FUNCTIONS + bce.URI_PREFIX + FunctionName
}
func getGetFunctionConfigurationUri(FunctionName string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FUNCTIONS + bce.URI_PREFIX + FunctionName + bce.URI_PREFIX + CONSTANT_CONFIGURATION
}
func getListAliasesUri(FunctionName string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FUNCTIONS + bce.URI_PREFIX + FunctionName + bce.URI_PREFIX + CONSTANT_ALIASES
}
func getListExecutionsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_EXECUTIONS
}
func getListFunctionsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FUNCTIONS
}
func getListTriggersUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_RELATION
}
func getListVersionsByFunctionUri(FunctionName string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FUNCTIONS + bce.URI_PREFIX + FunctionName + bce.URI_PREFIX + CONSTANT_VERSIONS
}
func getPublishVersionUri(FunctionName string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FUNCTIONS + bce.URI_PREFIX + FunctionName + bce.URI_PREFIX + CONSTANT_VERSIONS
}
func getGetExecutionHistoryUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_EXECUTION + bce.URI_PREFIX + CONSTANT_HISTORY
}
func getSetReservedConcurrencyUri(FunctionName string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FUNCTIONS + bce.URI_PREFIX + FunctionName + bce.URI_PREFIX + CONSTANT_CONCURRENCY
}
func getStartExecutionUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_EXECUTION + bce.URI_PREFIX + CONSTANT_START
}
func getStopExecutionUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_EXECUTION + bce.URI_PREFIX + CONSTANT_STOP
}
func getUpdateAliasUri(FunctionName string, AliasName string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FUNCTIONS + bce.URI_PREFIX + FunctionName + bce.URI_PREFIX + CONSTANT_ALIASES + bce.URI_PREFIX + AliasName
}
func getUpdateFunctionCodeUri(FunctionName string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FUNCTIONS + bce.URI_PREFIX + FunctionName + bce.URI_PREFIX + CONSTANT_CODE
}
func getUpdateFunctionConfigUri(FunctionName string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FUNCTIONS + bce.URI_PREFIX + FunctionName + bce.URI_PREFIX + CONSTANT_CONFIGURATION
}
func getUpdateTriggerUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_RELATION
}
func getUpdateFlowUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FLOW
}
func getListFlowUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_FLOWS
}
