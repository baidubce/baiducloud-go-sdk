package cfc

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"runtime"
	"testing"

	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/core/util/log"
)

var (
	CFC_CLIENT    *Client
	cfcTestServer *httptest.Server
)

func init() {
	cfcTestServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{}"))
	}))
	var err error
	CFC_CLIENT, err = NewClient("test-ak", "test-sk", cfcTestServer.URL)
	if err != nil {
		panic(err)
	}

	log.SetLogLevel(log.WARN)
}

func TestMain(m *testing.M) {
	code := m.Run()
	cfcTestServer.Close()
	os.Exit(code)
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
	createAliasRequest := &CreateAliasRequest{
		FunctionName:    util.PtrString(""),
		FunctionVersion: util.PtrString(""),
		Name:            util.PtrString(""),
		Description:     util.PtrString(""),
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
func TestClient_CreateFunction(t *testing.T) {
	Code := &Code{
		ZipFile:   util.PtrString(""),
		Publish:   util.PtrBool(false),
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
		Code:            Code,
		Description:     util.PtrString(""),
		Environment:     Environment,
		FunctionName:    util.PtrString(""),
		Handler:         util.PtrString(""),
		MemorySize:      util.PtrInt32(int32(0)),
		Runtime:         util.PtrString(""),
		Timeout:         util.PtrInt32(int32(0)),
		LogType:         util.PtrString(""),
		LogBosDir:       util.PtrString(""),
		VpcConfig:       VpcConfig,
		DeadLetterTopic: util.PtrString(""),
	}
	_, err := CFC_CLIENT.CreateFunction(createFunctionRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateTrigger(t *testing.T) {
	createTriggerRequest := &CreateTriggerRequest{
		Target: util.PtrString(""),
		Source: util.PtrString(""),
		Data:   nil,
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
func TestClient_DeleteAlias(t *testing.T) {
	deleteAliasRequest := &DeleteAliasRequest{
		FunctionName: util.PtrString(""),
		AliasName:    util.PtrString(""),
	}
	err := CFC_CLIENT.DeleteAlias(deleteAliasRequest)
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
func TestClient_Invocations(t *testing.T) {
	invocationsRequest := &InvocationsRequest{
		FunctionName:   util.PtrString(""),
		InvocationType: util.PtrString(""),
		LogType:        util.PtrString(""),
		Qualifier:      util.PtrString(""),
		Payload: map[string]interface{}{
			"key": "value",
		},
	}
	result, err := CFC_CLIENT.Invocations(invocationsRequest)
	if result != nil {
		defer result.Close()
	}
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetAlias(t *testing.T) {
	getAliasRequest := &GetAliasRequest{
		AliasName:    util.PtrString(""),
		FunctionName: util.PtrString(""),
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
func TestClient_GetFunction(t *testing.T) {
	getFunctionRequest := &GetFunctionRequest{
		FunctionName: util.PtrString(""),
		Qualifier:    util.PtrString(""),
	}
	_, err := CFC_CLIENT.GetFunction(getFunctionRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetFunctionConfiguration(t *testing.T) {
	getFunctionConfigurationRequest := &GetFunctionConfigurationRequest{
		FunctionName: util.PtrString(""),
		Qualifier:    util.PtrString(""),
	}
	_, err := CFC_CLIENT.GetFunctionConfiguration(getFunctionConfigurationRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ListAliases(t *testing.T) {
	listAliasesRequest := &ListAliasesRequest{
		FunctionName:    util.PtrString(""),
		FunctionVersion: util.PtrString(""),
		Marker:          util.PtrInt32(int32(0)),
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
func TestClient_ListFunctions(t *testing.T) {
	listFunctionsRequest := &ListFunctionsRequest{
		FunctionVersion: util.PtrString(""),
		Marker:          util.PtrInt32(int32(0)),
		MaxItems:        util.PtrInt32(int32(0)),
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
		Marker:       util.PtrInt32(int32(0)),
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
func TestClient_SetReservedConcurrency(t *testing.T) {
	setReservedConcurrencyRequest := &SetReservedConcurrencyRequest{
		FunctionName:                 util.PtrString(""),
		ReservedConcurrentExecutions: util.PtrInt32(int32(0)),
	}
	err := CFC_CLIENT.SetReservedConcurrency(setReservedConcurrencyRequest)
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
	updateAliasRequest := &UpdateAliasRequest{
		FunctionName:    util.PtrString(""),
		AliasName:       util.PtrString(""),
		FunctionVersion: util.PtrString(""),
		Description:     util.PtrString(""),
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
func TestClient_UpdateFunctionCode(t *testing.T) {
	updateFunctionCodeRequest := &UpdateFunctionCodeRequest{
		FunctionName: util.PtrString(""),
		ZipFile:      util.PtrString(""),
		BosBucket:    util.PtrString(""),
		BosObject:    util.PtrString(""),
		Publish:      util.PtrBool(false),
		DryRun:       util.PtrBool(false),
	}
	_, err := CFC_CLIENT.UpdateFunctionCode(updateFunctionCodeRequest)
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
		FunctionName:    util.PtrString(""),
		Timeout:         util.PtrInt32(int32(0)),
		Description:     util.PtrString(""),
		Handler:         util.PtrString(""),
		Runtime:         util.PtrString(""),
		Environment:     Environment,
		MemorySize:      util.PtrInt32(int32(0)),
		LogType:         util.PtrString(""),
		LogBosDir:       util.PtrString(""),
		VpcConfig:       VpcConfig,
		DeadLetterTopic: util.PtrString(""),
	}
	_, err := CFC_CLIENT.UpdateFunctionConfig(updateFunctionConfigRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateTrigger(t *testing.T) {
	updateTriggerRequest := &UpdateTriggerRequest{
		RelationId: util.PtrString(""),
		Target:     util.PtrString(""),
		Source:     util.PtrString(""),
		Data:       nil,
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
