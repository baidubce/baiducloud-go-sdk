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
	err := CFC_CLIENT.CreateFunction(createFunctionRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateTrigger(t *testing.T) {
	Data := make(map[string]string)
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
func TestClient_CreateWorkflowCreateFlow(t *testing.T) {
	createWorkflowCreateFlowRequest := &CreateWorkflowCreateFlowRequest{
		Name:        util.PtrString(""),
		CfcType:     util.PtrString(""),
		Definition:  util.PtrString(""),
		Description: util.PtrString(""),
	}
	result := &CreateWorkflowCreateFlowResponse{}
	result, err := CFC_CLIENT.CreateWorkflowCreateFlow(createWorkflowCreateFlowRequest)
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
func TestClient_DeleteAliasInformation(t *testing.T) {
	deleteAliasInformationRequest := &DeleteAliasInformationRequest{
		FunctionName: util.PtrString(""),
		AliasName:    util.PtrString(""),
	}
	err := CFC_CLIENT.DeleteAliasInformation(deleteAliasInformationRequest)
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
func TestClient_FunctionCallInterface(t *testing.T) {
	functionCallInterfaceRequest := &FunctionCallInterfaceRequest{
		FunctionName:   util.PtrString(""),
		InvocationType: util.PtrString(""),
		LogType:        util.PtrString(""),
		Qualifier:      util.PtrString(""),
	}
	err := CFC_CLIENT.FunctionCallInterface(functionCallInterfaceRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetAliasInformation(t *testing.T) {
	getAliasInformationRequest := &GetAliasInformationRequest{
		AliasName:    util.PtrString(""),
		FunctionName: util.PtrString(""),
	}
	result := &GetAliasInformationResponse{}
	result, err := CFC_CLIENT.GetAliasInformation(getAliasInformationRequest)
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
	err := CFC_CLIENT.GetFunction(getFunctionRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetFunctionConfiguration(t *testing.T) {
	getFunctionConfigurationRequest := &GetFunctionConfigurationRequest{
		FunctionName: util.PtrString(""),
		Qualifier:    util.PtrString(""),
	}
	err := CFC_CLIENT.GetFunctionConfiguration(getFunctionConfigurationRequest)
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
func TestClient_RetrieveExecutionHistory(t *testing.T) {
	retrieveExecutionHistoryRequest := &RetrieveExecutionHistoryRequest{
		FlowName:      util.PtrString(""),
		ExecutionName: util.PtrString(""),
		Limit:         util.PtrInt32(int32(0)),
	}
	result := &RetrieveExecutionHistoryResponse{}
	result, err := CFC_CLIENT.RetrieveExecutionHistory(retrieveExecutionHistoryRequest)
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
func TestClient_UpdateAliasInformation(t *testing.T) {
	updateAliasInformationRequest := &UpdateAliasInformationRequest{
		FunctionName:    util.PtrString(""),
		AliasName:       util.PtrString(""),
		FunctionVersion: util.PtrString(""),
		Description:     util.PtrString(""),
	}
	result := &UpdateAliasInformationResponse{}
	result, err := CFC_CLIENT.UpdateAliasInformation(updateAliasInformationRequest)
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
	err := CFC_CLIENT.UpdateFunctionCode(updateFunctionCodeRequest)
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
	err := CFC_CLIENT.UpdateFunctionConfig(updateFunctionConfigRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateTrigger(t *testing.T) {
	Data := make(map[string]string)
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
func TestClient_UpdateWorkflow(t *testing.T) {
	updateWorkflowRequest := &UpdateWorkflowRequest{
		Name:        util.PtrString(""),
		CfcType:     util.PtrString(""),
		Definition:  util.PtrString(""),
		Description: util.PtrString(""),
	}
	result := &UpdateWorkflowResponse{}
	result, err := CFC_CLIENT.UpdateWorkflow(updateWorkflowRequest)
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
func TestClient_WorkflowListListflow(t *testing.T) {
	result := &WorkflowListListflowResponse{}
	result, err := CFC_CLIENT.WorkflowListListflow()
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
