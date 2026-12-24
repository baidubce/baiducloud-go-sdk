package cfc

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/core/util/log"
)

var (
	CFC_CLIENT *Client
)

// For security reason, ak/sk should not hard write here.
type Conf struct {
	AK       string
	SK       string
	Endpoint string
}

func init() {
	_, f, _, _ := runtime.Caller(0)
	conf := filepath.Join(filepath.Dir(f), "config.json")
	fp, err := os.Open(conf)
	if err != nil {
		log.Fatal("config json file of ak/sk not given:", conf)
		os.Exit(1)
	}
	decoder := json.NewDecoder(fp)
	confObj := &Conf{}
	decoder.Decode(confObj)

	// ==== AK/SK 鉴权 ====
	CFC_CLIENT, _ = NewClient(confObj.AK, confObj.SK, confObj.Endpoint)

	log.SetLogLevel(log.WARN)
}

// ExpectEqual is the helper function for test each case
func ExpectEqual(alert func(format string, args ...interface{}),
	expected interface{}, actual interface{}) bool {
	expectedValue, actualValue := reflect.ValueOf(expected), reflect.ValueOf(actual)
	equal := false
	switch {
	case expected == nil && actual == nil:
		return true
	case expected != nil && actual == nil:
		equal = expectedValue.IsNil()
	case expected == nil && actual != nil:
		equal = actualValue.IsNil()
	default:
		if actualType := reflect.TypeOf(actual); actualType != nil {
			if expectedValue.IsValid() && expectedValue.Type().ConvertibleTo(actualType) {
				equal = reflect.DeepEqual(expectedValue.Convert(actualType).Interface(), actual)
			}
		}
	}
	if !equal {
		_, file, line, _ := runtime.Caller(1)
		alert("%s:%d: missmatch, expect %v but %v", file, line, expected, actual)
		return false
	}
	return true
}

func TestClient_CreateAlias(t *testing.T) {
	AdditionalVersionWeights := make(map[string]float64)
	createAliasRequest := &CreateAliasRequest{
		FunctionName:             util.PtrString(""),
		Name:                     util.PtrString(""),
		FunctionVersion:          util.PtrString(""),
		Description:              util.PtrString(""),
		AdditionalVersionWeights: &AdditionalVersionWeights,
	}
	result := &CreateAliasResponse{}
	result, err := CFC_CLIENT.CreateAlias(createAliasRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateEventSourceMapping(t *testing.T) {
	createEventSourceMappingRequest := &CreateEventSourceMappingRequest{
		FunctionName:              util.PtrString(""),
		EventSourceBrn:            util.PtrString(""),
		StartingPosition:          util.PtrString(""),
		BatchSize:                 util.PtrInt32(int32(0)),
		Enabled:                   util.PtrBool(false),
		CfcType:                   util.PtrString(""),
		StartingPositionTimestamp: util.PtrString(""),
		ClusterID:                 util.PtrString(""),
		ConsumerGroupId:           util.PtrString(""),
		UserName:                  util.PtrString(""),
		Password:                  util.PtrString(""),
		MetaHostEndpoint:          util.PtrString(""),
		MetaHostPort:              util.PtrInt32(int32(0)),
		ClusterName:               util.PtrString(""),
		PipeName:                  util.PtrString(""),
		PipeletNum:                util.PtrInt32(int32(0)),
		StartPoint:                util.PtrInt64(int64(0)),
		ACLName:                   util.PtrString(""),
		ACLPassword:               util.PtrString(""),
	}
	result := &CreateEventSourceMappingResponse{}
	result, err := CFC_CLIENT.CreateEventSourceMapping(createEventSourceMappingRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateFlow(t *testing.T) {
	createFlowRequest := &CreateFlowRequest{
		Name:        util.PtrString(""),
		CfcType:     util.PtrString(""),
		Definition:  util.PtrString(""),
		Description: util.PtrString(""),
	}
	result := &CreateFlowResponse{}
	result, err := CFC_CLIENT.CreateFlow(createFlowRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateFunction(t *testing.T) {
	Code := &Code{
		ZipFile:   util.PtrString(""),
		BosBucket: util.PtrString(""),
		BosObject: util.PtrString(""),
	}
	Environment := &Environment{
		Variables: nil,
	}
	VpcConfig := &VpcConfig{
		VpcId:            util.PtrString(""),
		SubnetIds:        []*string{},
		SecurityGroupIds: []*string{},
	}
	createFunctionRequest := &CreateFunctionRequest{
		FunctionName:       util.PtrString(""),
		Runtime:            util.PtrString(""),
		Code:               Code,
		Publish:            util.PtrBool(false),
		Description:        util.PtrString(""),
		Handler:            util.PtrString(""),
		MemorySize:         util.PtrInt32(int32(0)),
		Timeout:            util.PtrInt32(int32(0)),
		Environment:        Environment,
		Role:               util.PtrString(""),
		LogType:            util.PtrString(""),
		LogBosDir:          util.PtrString(""),
		BlsLogSet:          util.PtrString(""),
		DeadLetterTopic:    util.PtrString(""),
		VpcConfig:          VpcConfig,
		PodConcurrentQuota: util.PtrInt32(int32(0)),
		ServiceName:        util.PtrString(""),
	}
	result := &CreateFunctionResponse{}
	result, err := CFC_CLIENT.CreateFunction(createFunctionRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateTrigger(t *testing.T) {
	Data := &RelationConfiguration{
		Name:              util.PtrString(""),
		GroupID:           util.PtrString(""),
		ApiName:           util.PtrString(""),
		ApiID:             util.PtrString(""),
		GroupName:         util.PtrString(""),
		FunctionBrn:       util.PtrString(""),
		Method:            util.PtrString(""),
		AuthConfig:        util.PtrString(""),
		Protocol:          util.PtrString(""),
		DeployStage:       util.PtrString(""),
		StageTag:          []*string{},
		EndpointPrefix:    util.PtrString(""),
		Description:       util.PtrString(""),
		ResourcePath:      util.PtrString(""),
		AuthType:          util.PtrString(""),
		IsBinary:          util.PtrBool(false),
		InternetForbidden: util.PtrBool(false),
		JwtConfig: &TriggerJwtConfig{
			Jwks: &TriggerJwks{
				Keys: []*TriggerJwk{},
			},
			TokenExtractors: []*TriggerTokenExtractor{},
			ClaimMapping:    []*TriggerClaimMapping{},
			PathMatchMode:   util.PtrString(""),
			PathPatterns:    []*string{},
		},
		BearerConfig: &TriggerBearerConfig{
			Tokens:        []*TriggerBearerToken{},
			PathMatchMode: util.PtrString(""),
			PathPatterns:  []*string{},
		},
		Brn:                util.PtrString(""),
		EventType:          nil,
		Resource:           util.PtrString(""),
		Status:             util.PtrString(""),
		Prefix:             util.PtrString(""),
		Suffix:             util.PtrString(""),
		Domains:            []*string{},
		Domain:             util.PtrString(""),
		Path:               util.PtrString(""),
		Remark:             util.PtrString(""),
		Enabled:            util.PtrString(""),
		Input:              util.PtrString(""),
		ScheduleExpression: util.PtrString(""),
		InstanceId:         util.PtrString(""),
		McpServiceName:     util.PtrString(""),
		AccessPath:         util.PtrString(""),
		UpstreamPath:       util.PtrString(""),
		AuthEnabled:        util.PtrBool(false),
		AllowedConsumers:   []*string{},
		McpServiceType:     util.PtrString(""),
		McpProtocol:        util.PtrString(""),
		McpServerHosts:     []*string{},
		CreateTime:         util.PtrString(""),
		LogStreamName:      util.PtrString(""),
		Logrecord:          util.PtrString(""),
		TriggerInterval:    util.PtrString(""),
	}
	createTriggerRequest := &CreateTriggerRequest{
		Target: util.PtrString(""),
		Source: util.PtrString(""),
		Data:   Data,
	}
	result := &CreateTriggerResponse{}
	result, err := CFC_CLIENT.CreateTrigger(createTriggerRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteAlias(t *testing.T) {
	deleteAliasRequest := &DeleteAliasRequest{
		FunctionName: util.PtrString(""),
		AliasName:    util.PtrString(""),
	}
	err := CFC_CLIENT.DeleteAlias(deleteAliasRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteEventSourceMapping(t *testing.T) {
	deleteEventSourceMappingRequest := &DeleteEventSourceMappingRequest{
		UUID: util.PtrString(""),
	}
	err := CFC_CLIENT.DeleteEventSourceMapping(deleteEventSourceMappingRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteFunction(t *testing.T) {
	deleteFunctionRequest := &DeleteFunctionRequest{
		FunctionName: util.PtrString(""),
		Qualifier:    util.PtrString(""),
	}
	err := CFC_CLIENT.DeleteFunction(deleteFunctionRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteReservedConcurrency(t *testing.T) {
	deleteReservedConcurrencyRequest := &DeleteReservedConcurrencyRequest{
		FunctionName: util.PtrString(""),
	}
	err := CFC_CLIENT.DeleteReservedConcurrency(deleteReservedConcurrencyRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteTrigger(t *testing.T) {
	deleteTriggerRequest := &DeleteTriggerRequest{
		Target:     util.PtrString(""),
		Source:     util.PtrString(""),
		RelationId: util.PtrString(""),
	}
	err := CFC_CLIENT.DeleteTrigger(deleteTriggerRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteWorkflow(t *testing.T) {
	deleteWorkflowRequest := &DeleteWorkflowRequest{
		FlowName: util.PtrString(""),
	}
	err := CFC_CLIENT.DeleteWorkflow(deleteWorkflowRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DescribeExecution(t *testing.T) {
	describeExecutionRequest := &DescribeExecutionRequest{
		FlowName:      util.PtrString(""),
		ExecutionName: util.PtrString(""),
	}
	result := &DescribeExecutionResponse{}
	result, err := CFC_CLIENT.DescribeExecution(describeExecutionRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DescribeFlow(t *testing.T) {
	describeFlowRequest := &DescribeFlowRequest{
		FlowName: util.PtrString(""),
	}
	result := &DescribeFlowResponse{}
	result, err := CFC_CLIENT.DescribeFlow(describeFlowRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetAlias(t *testing.T) {
	getAliasRequest := &GetAliasRequest{
		FunctionName: util.PtrString(""),
		AliasName:    util.PtrString(""),
	}
	result := &GetAliasResponse{}
	result, err := CFC_CLIENT.GetAlias(getAliasRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetEventSourceMapping(t *testing.T) {
	getEventSourceMappingRequest := &GetEventSourceMappingRequest{
		UUID: util.PtrString(""),
	}
	result := &GetEventSourceMappingResponse{}
	result, err := CFC_CLIENT.GetEventSourceMapping(getEventSourceMappingRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetExecutionHistory(t *testing.T) {
	getExecutionHistoryRequest := &GetExecutionHistoryRequest{
		FlowName:      util.PtrString(""),
		ExecutionName: util.PtrString(""),
		Limit:         util.PtrInt32(int32(0)),
	}
	result := &GetExecutionHistoryResponse{}
	result, err := CFC_CLIENT.GetExecutionHistory(getExecutionHistoryRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetFunction(t *testing.T) {
	getFunctionRequest := &GetFunctionRequest{
		FunctionName: util.PtrString(""),
		Qualifier:    util.PtrString(""),
	}
	result := &GetFunctionResponse{}
	result, err := CFC_CLIENT.GetFunction(getFunctionRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetFunctionConfiguration(t *testing.T) {
	getFunctionConfigurationRequest := &GetFunctionConfigurationRequest{
		FunctionName: util.PtrString(""),
		Qualifier:    util.PtrString(""),
	}
	result := &GetFunctionConfigurationResponse{}
	result, err := CFC_CLIENT.GetFunctionConfiguration(getFunctionConfigurationRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_Invocations(t *testing.T) {
	invocationsRequest := &InvocationsRequest{
		FunctionName:   util.PtrString(""),
		InvocationType: util.PtrString(""),
		LogType:        util.PtrString(""),
		Qualifier:      util.PtrString(""),
		Body:           nil,
	}
	result := &InvocationsResponse{}
	result, err := CFC_CLIENT.Invocations(invocationsRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ListAliases(t *testing.T) {
	listAliasesRequest := &ListAliasesRequest{
		FunctionName:    util.PtrString(""),
		FunctionVersion: util.PtrString(""),
		Marker:          util.PtrString(""),
		MaxItems:        util.PtrInt32(int32(0)),
	}
	result := &ListAliasesResponse{}
	result, err := CFC_CLIENT.ListAliases(listAliasesRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ListEventSourceMappings(t *testing.T) {
	listEventSourceMappingsRequest := &ListEventSourceMappingsRequest{
		FunctionName: util.PtrString(""),
		Marker:       util.PtrString(""),
		MaxItems:     util.PtrInt32(int32(0)),
	}
	result := &ListEventSourceMappingsResponse{}
	result, err := CFC_CLIENT.ListEventSourceMappings(listEventSourceMappingsRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ListExecutions(t *testing.T) {
	listExecutionsRequest := &ListExecutionsRequest{
		FlowName: util.PtrString(""),
	}
	result := &ListExecutionsResponse{}
	result, err := CFC_CLIENT.ListExecutions(listExecutionsRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ListFlow(t *testing.T) {
	result := &ListFlowResponse{}
	result, err := CFC_CLIENT.ListFlow()
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ListFunctions(t *testing.T) {
	listFunctionsRequest := &ListFunctionsRequest{
		FunctionVersion: util.PtrString(""),
		Marker:          util.PtrString(""),
		MaxItems:        util.PtrInt32(int32(0)),
		Page:            util.PtrInt32(int32(0)),
		PageSize:        util.PtrInt32(int32(0)),
		SearchFN:        util.PtrString(""),
		Runtime:         util.PtrString(""),
		ServiceName:     util.PtrString(""),
	}
	result := &ListFunctionsResponse{}
	result, err := CFC_CLIENT.ListFunctions(listFunctionsRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ListTriggers(t *testing.T) {
	listTriggersRequest := &ListTriggersRequest{
		FunctionBrn: util.PtrString(""),
		ScopeType:   util.PtrString(""),
	}
	result := &ListTriggersResponse{}
	result, err := CFC_CLIENT.ListTriggers(listTriggersRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ListVersionsByFunction(t *testing.T) {
	listVersionsByFunctionRequest := &ListVersionsByFunctionRequest{
		FunctionName: util.PtrString(""),
		Marker:       util.PtrString(""),
		MaxItems:     util.PtrInt32(int32(0)),
	}
	result := &ListVersionsByFunctionResponse{}
	result, err := CFC_CLIENT.ListVersionsByFunction(listVersionsByFunctionRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_PublishVersion(t *testing.T) {
	publishVersionRequest := &PublishVersionRequest{
		FunctionName: util.PtrString(""),
		Description:  util.PtrString(""),
		CodeSha256:   util.PtrString(""),
	}
	result := &PublishVersionResponse{}
	result, err := CFC_CLIENT.PublishVersion(publishVersionRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_SetReservedConcurrency(t *testing.T) {
	setReservedConcurrencyRequest := &SetReservedConcurrencyRequest{
		FunctionName:                 util.PtrString(""),
		ReservedConcurrentExecutions: util.PtrInt32(int32(0)),
	}
	result := &SetReservedConcurrencyResponse{}
	result, err := CFC_CLIENT.SetReservedConcurrency(setReservedConcurrencyRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_StartExecution(t *testing.T) {
	startExecutionRequest := &StartExecutionRequest{
		FlowName:      util.PtrString(""),
		ExecutionName: util.PtrString(""),
		Input:         util.PtrString(""),
	}
	result := &StartExecutionResponse{}
	result, err := CFC_CLIENT.StartExecution(startExecutionRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_StopExecution(t *testing.T) {
	stopExecutionRequest := &StopExecutionRequest{
		FlowName:      util.PtrString(""),
		ExecutionName: util.PtrString(""),
	}
	result := &StopExecutionResponse{}
	result, err := CFC_CLIENT.StopExecution(stopExecutionRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateAlias(t *testing.T) {
	AdditionalVersionWeights := make(map[string]float64)
	updateAliasRequest := &UpdateAliasRequest{
		FunctionName:             util.PtrString(""),
		AliasName:                util.PtrString(""),
		FunctionVersion:          util.PtrString(""),
		Description:              util.PtrString(""),
		AdditionalVersionWeights: &AdditionalVersionWeights,
	}
	result := &UpdateAliasResponse{}
	result, err := CFC_CLIENT.UpdateAlias(updateAliasRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateEventSourceMapping(t *testing.T) {
	updateEventSourceMappingRequest := &UpdateEventSourceMappingRequest{
		UUID:             util.PtrString(""),
		BatchSize:        util.PtrInt32(int32(0)),
		Enabled:          util.PtrBool(false),
		FunctionName:     util.PtrString(""),
		EventSourceBrn:   util.PtrString(""),
		CfcType:          util.PtrString(""),
		MetaHostEndpoint: util.PtrString(""),
		MetaHostPort:     util.PtrInt32(int32(0)),
		ClusterName:      util.PtrString(""),
		PipeName:         util.PtrString(""),
		PipeletNum:       util.PtrInt32(int32(0)),
		StartPoint:       util.PtrInt64(int64(0)),
		ACLName:          util.PtrString(""),
		ACLPassword:      util.PtrString(""),
	}
	result := &UpdateEventSourceMappingResponse{}
	result, err := CFC_CLIENT.UpdateEventSourceMapping(updateEventSourceMappingRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateFlow(t *testing.T) {
	updateFlowRequest := &UpdateFlowRequest{
		Name:        util.PtrString(""),
		CfcType:     util.PtrString(""),
		Definition:  util.PtrString(""),
		Description: util.PtrString(""),
	}
	result := &UpdateFlowResponse{}
	result, err := CFC_CLIENT.UpdateFlow(updateFlowRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateFunctionCode(t *testing.T) {
	updateFunctionCodeRequest := &UpdateFunctionCodeRequest{
		FunctionName: util.PtrString(""),
		ZipFile:      util.PtrString(""),
		BosBucket:    util.PtrString(""),
		BosObject:    util.PtrString(""),
		Publish:      util.PtrBool(false),
		DryRun:       util.PtrBool(false),
	}
	result := &UpdateFunctionCodeResponse{}
	result, err := CFC_CLIENT.UpdateFunctionCode(updateFunctionCodeRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateFunctionConfig(t *testing.T) {
	Environment := &Environment{
		Variables: nil,
	}
	VpcConfig := &VpcConfig{
		VpcId:            util.PtrString(""),
		SubnetIds:        []*string{},
		SecurityGroupIds: []*string{},
	}
	updateFunctionConfigRequest := &UpdateFunctionConfigRequest{
		FunctionName:       util.PtrString(""),
		Qualifier:          util.PtrString(""),
		Version:            util.PtrString(""),
		Runtime:            util.PtrString(""),
		Description:        util.PtrString(""),
		Handler:            util.PtrString(""),
		MemorySize:         util.PtrInt32(int32(0)),
		Timeout:            util.PtrInt32(int32(0)),
		Environment:        Environment,
		Role:               util.PtrString(""),
		LogType:            util.PtrString(""),
		LogBosDir:          util.PtrString(""),
		BlsLogSet:          util.PtrString(""),
		DeadLetterTopic:    util.PtrString(""),
		VpcConfig:          VpcConfig,
		PodConcurrentQuota: util.PtrInt32(int32(0)),
		ServiceName:        util.PtrString(""),
	}
	result := &UpdateFunctionConfigResponse{}
	result, err := CFC_CLIENT.UpdateFunctionConfig(updateFunctionConfigRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateTrigger(t *testing.T) {
	Data := &RelationConfiguration{
		Name:              util.PtrString(""),
		GroupID:           util.PtrString(""),
		ApiName:           util.PtrString(""),
		ApiID:             util.PtrString(""),
		GroupName:         util.PtrString(""),
		FunctionBrn:       util.PtrString(""),
		Method:            util.PtrString(""),
		AuthConfig:        util.PtrString(""),
		Protocol:          util.PtrString(""),
		DeployStage:       util.PtrString(""),
		StageTag:          []*string{},
		EndpointPrefix:    util.PtrString(""),
		Description:       util.PtrString(""),
		ResourcePath:      util.PtrString(""),
		AuthType:          util.PtrString(""),
		IsBinary:          util.PtrBool(false),
		InternetForbidden: util.PtrBool(false),
		JwtConfig: &TriggerJwtConfig{
			Jwks: &TriggerJwks{
				Keys: []*TriggerJwk{},
			},
			TokenExtractors: []*TriggerTokenExtractor{},
			ClaimMapping:    []*TriggerClaimMapping{},
			PathMatchMode:   util.PtrString(""),
			PathPatterns:    []*string{},
		},
		BearerConfig: &TriggerBearerConfig{
			Tokens:        []*TriggerBearerToken{},
			PathMatchMode: util.PtrString(""),
			PathPatterns:  []*string{},
		},
		Brn:                util.PtrString(""),
		EventType:          nil,
		Resource:           util.PtrString(""),
		Status:             util.PtrString(""),
		Prefix:             util.PtrString(""),
		Suffix:             util.PtrString(""),
		Domains:            []*string{},
		Domain:             util.PtrString(""),
		Path:               util.PtrString(""),
		Remark:             util.PtrString(""),
		Enabled:            util.PtrString(""),
		Input:              util.PtrString(""),
		ScheduleExpression: util.PtrString(""),
		InstanceId:         util.PtrString(""),
		McpServiceName:     util.PtrString(""),
		AccessPath:         util.PtrString(""),
		UpstreamPath:       util.PtrString(""),
		AuthEnabled:        util.PtrBool(false),
		AllowedConsumers:   []*string{},
		McpServiceType:     util.PtrString(""),
		McpProtocol:        util.PtrString(""),
		McpServerHosts:     []*string{},
		CreateTime:         util.PtrString(""),
		LogStreamName:      util.PtrString(""),
		Logrecord:          util.PtrString(""),
		TriggerInterval:    util.PtrString(""),
	}
	updateTriggerRequest := &UpdateTriggerRequest{
		RelationId: util.PtrString(""),
		Sid:        util.PtrString(""),
		Target:     util.PtrString(""),
		Source:     util.PtrString(""),
		Data:       Data,
	}
	result := &UpdateTriggerResponse{}
	result, err := CFC_CLIENT.UpdateTrigger(updateTriggerRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
