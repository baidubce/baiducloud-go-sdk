package agentworks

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
	AGENTWORKS_CLIENT *Client
)

// For security reason, ak/sk should not hard write here.
type Conf struct {
	AK        string
	SK        string
	Endpoint  string
	ApiKey    string
	SecretKey string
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
	// AGENTWORKS_CLIENT, _ = NewClient(confObj.AK, confObj.SK, confObj.Endpoint)

	// ==== AccessToken 鉴权（API Key / Secret Key 换取 AccessToken）====
	// AGENTWORKS_CLIENT, _ = NewClientWithAccessToken(confObj.ApiKey, confObj.SecretKey, confObj.Endpoint)

	// ==== API Key 鉴权 ====
	AGENTWORKS_CLIENT, _ = NewClientWithApiKey(confObj.ApiKey, confObj.Endpoint)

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

func TestClient_CancelTurn(t *testing.T) {
	cancelTurnRequest := &CancelTurnRequest{
		SessionId: util.PtrString(""),
	}
	result := &CancelTurnResponse{}
	result, err := AGENTWORKS_CLIENT.CancelTurn(cancelTurnRequest)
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
func TestClient_CheckModelConnectivity(t *testing.T) {
	checkModelConnectivityRequest := &CheckModelConnectivityRequest{
		ServiceId: util.PtrString(""),
		BaseURL:   util.PtrString(""),
		ApiKey:    util.PtrString(""),
	}
	result := &CheckModelConnectivityResponse{}
	result, err := AGENTWORKS_CLIENT.CheckModelConnectivity(checkModelConnectivityRequest)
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
func TestClient_CreateAgent(t *testing.T) {
	Metadata := &Metadata{
		Name:        util.PtrString(""),
		Description: util.PtrString(""),
	}
	Spec := &Spec{
		HarnessType:    util.PtrString(""),
		HarnessVersion: util.PtrString(""),
		Model: &Model{
			ModelId: util.PtrString(""),
			Params: &ModelParams{
				Temperature: util.PtrFloat64(float64(0)),
				TopP:        util.PtrFloat64(float64(0)),
			},
		},
		SystemPrompt: util.PtrString(""),
		Skills:       []*string{},
		SetupScript:  util.PtrString(""),
		Capabilities: []*string{},
		Limits: &Limits{
			MaxLifetime: util.PtrString(""),
			IdleTimeout: util.PtrString(""),
			MaxTurns:    util.PtrInt32(int32(0)),
		},
		Network: &Network{
			AllowInternetAccess: util.PtrBool(false),
			AllowOut:            []*string{},
			DenyOut:             []*string{},
			CrossVpc: &CrossVPC{
				VpcId:           util.PtrString(""),
				SubnetId:        util.PtrString(""),
				SecurityGroupId: util.PtrString(""),
				RouteAllTraffic: util.PtrBool(false),
			},
		},
		MemorySpaces: []*MemorySpaceBinding{},
		McpServers:   []*string{},
		HarnessConfig: &HarnessConfig{
			Tools: &ToolsConfig{
				Builtin: []*string{},
				Deny:    []*string{},
				Bash:    nil,
			},
		},
	}
	createAgentRequest := &CreateAgentRequest{
		Metadata: Metadata,
		Spec:     Spec,
	}
	result := &CreateAgentResponse{}
	result, err := AGENTWORKS_CLIENT.CreateAgent(createAgentRequest)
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
func TestClient_CreateMcp(t *testing.T) {
	Remote := &McpRemote{
		Transport: util.PtrString(""),
		Url:       util.PtrString(""),
		Headers:   []*KeyValue{},
	}
	Local := &McpLocal{
		Command: util.PtrString(""),
		Args:    []*string{},
		Env:     []*KeyValue{},
	}
	createMcpRequest := &CreateMcpRequest{
		Name:        util.PtrString(""),
		Description: util.PtrString(""),
		ServerType:  util.PtrString(""),
		Enabled:     util.PtrBool(false),
		Remote:      Remote,
		Local:       Local,
	}
	result := &CreateMcpResponse{}
	result, err := AGENTWORKS_CLIENT.CreateMcp(createMcpRequest)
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
func TestClient_CreateModelService(t *testing.T) {
	createModelServiceRequest := &CreateModelServiceRequest{
		Source:            util.PtrString(""),
		ModelName:         util.PtrString(""),
		DownstreamModelId: util.PtrString(""),
		BaseURL:           util.PtrString(""),
		ApiKey:            util.PtrString(""),
		ContextWindow:     util.PtrInt32(int32(0)),
		MaxOutput:         util.PtrInt32(int32(0)),
	}
	result := &CreateModelServiceResponse{}
	result, err := AGENTWORKS_CLIENT.CreateModelService(createModelServiceRequest)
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
func TestClient_CreateSession(t *testing.T) {
	createSessionRequest := &CreateSessionRequest{
		AgentName: util.PtrString(""),
		EnvVars:   nil,
		FileIds:   []*string{},
	}
	result := &CreateSessionResponse{}
	result, err := AGENTWORKS_CLIENT.CreateSession(createSessionRequest)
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
func TestClient_DeleteAgent(t *testing.T) {
	deleteAgentRequest := &DeleteAgentRequest{
		AgentName: util.PtrString(""),
		AgentId:   util.PtrString(""),
	}
	result := &DeleteAgentResponse{}
	result, err := AGENTWORKS_CLIENT.DeleteAgent(deleteAgentRequest)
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
func TestClient_DeleteConversation(t *testing.T) {
	deleteConversationRequest := &DeleteConversationRequest{
		SessionId: util.PtrString(""),
	}
	result := &DeleteConversationResponse{}
	result, err := AGENTWORKS_CLIENT.DeleteConversation(deleteConversationRequest)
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
func TestClient_DeleteFile(t *testing.T) {
	deleteFileRequest := &DeleteFileRequest{
		FileId: util.PtrString(""),
	}
	result := &DeleteFileResponse{}
	result, err := AGENTWORKS_CLIENT.DeleteFile(deleteFileRequest)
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
func TestClient_DeleteMcp(t *testing.T) {
	deleteMcpRequest := &DeleteMcpRequest{
		McpId: util.PtrString(""),
	}
	result := &DeleteMcpResponse{}
	result, err := AGENTWORKS_CLIENT.DeleteMcp(deleteMcpRequest)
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
func TestClient_DeleteModelService(t *testing.T) {
	deleteModelServiceRequest := &DeleteModelServiceRequest{
		ServiceId: util.PtrString(""),
	}
	result := &DeleteModelServiceResponse{}
	result, err := AGENTWORKS_CLIENT.DeleteModelService(deleteModelServiceRequest)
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
func TestClient_DownloadFile(t *testing.T) {
	downloadFileRequest := &DownloadFileRequest{
		FileId: util.PtrString(""),
	}
	result, err := AGENTWORKS_CLIENT.DownloadFile(downloadFileRequest)
	if result != nil {
		defer result.Close()
	}
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_QueryASingleChatRecord(t *testing.T) {
	queryASingleChatRecordRequest := &QueryASingleChatRecordRequest{
		SessionId: util.PtrString(""),
		MessageId: util.PtrString(""),
	}
	result := &QueryASingleChatRecordResponse{}
	result, err := AGENTWORKS_CLIENT.QueryASingleChatRecord(queryASingleChatRecordRequest)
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
func TestClient_QueryASingleSession(t *testing.T) {
	queryASingleSessionRequest := &QueryASingleSessionRequest{
		SessionId: util.PtrString(""),
	}
	result := &QueryASingleSessionResponse{}
	result, err := AGENTWORKS_CLIENT.QueryASingleSession(queryASingleSessionRequest)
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
func TestClient_QueryAgentDetails(t *testing.T) {
	queryAgentDetailsRequest := &QueryAgentDetailsRequest{
		AgentName: util.PtrString(""),
		AgentId:   util.PtrString(""),
	}
	result := &QueryAgentDetailsResponse{}
	result, err := AGENTWORKS_CLIENT.QueryAgentDetails(queryAgentDetailsRequest)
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
func TestClient_QueryAgentList(t *testing.T) {
	queryAgentListRequest := &QueryAgentListRequest{
		AgentNamePrefix: util.PtrString(""),
		HarnessType:     util.PtrString(""),
		Status:          util.PtrString(""),
		PageNo:          util.PtrInt32(int32(0)),
		PageSize:        util.PtrInt32(int32(0)),
	}
	result := &QueryAgentListResponse{}
	result, err := AGENTWORKS_CLIENT.QueryAgentList(queryAgentListRequest)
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
func TestClient_QueryChatHistoryList(t *testing.T) {
	queryChatHistoryListRequest := &QueryChatHistoryListRequest{
		SessionId: util.PtrString(""),
		Marker:    util.PtrString(""),
		MaxKeys:   util.PtrInt32(int32(0)),
		Order:     util.PtrString(""),
		Kinds:     []*string{},
	}
	result := &QueryChatHistoryListResponse{}
	result, err := AGENTWORKS_CLIENT.QueryChatHistoryList(queryChatHistoryListRequest)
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
func TestClient_QueryFileList(t *testing.T) {
	queryFileListRequest := &QueryFileListRequest{
		Source:    util.PtrString(""),
		AgentId:   util.PtrString(""),
		SessionId: util.PtrString(""),
		FileId:    util.PtrString(""),
		Name:      util.PtrString(""),
		PageNo:    util.PtrInt32(int32(0)),
		PageSize:  util.PtrInt32(int32(0)),
	}
	result := &QueryFileListResponse{}
	result, err := AGENTWORKS_CLIENT.QueryFileList(queryFileListRequest)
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
func TestClient_QueryMcpDetails(t *testing.T) {
	queryMcpDetailsRequest := &QueryMcpDetailsRequest{
		McpId: util.PtrString(""),
	}
	result := &QueryMcpDetailsResponse{}
	result, err := AGENTWORKS_CLIENT.QueryMcpDetails(queryMcpDetailsRequest)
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
func TestClient_QueryMcpList(t *testing.T) {
	queryMcpListRequest := &QueryMcpListRequest{
		NamePrefix: util.PtrString(""),
		ServerType: util.PtrString(""),
		PageNo:     util.PtrInt32(int32(0)),
		PageSize:   util.PtrInt32(int32(0)),
	}
	result := &QueryMcpListResponse{}
	result, err := AGENTWORKS_CLIENT.QueryMcpList(queryMcpListRequest)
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
func TestClient_QueryMcpToolList(t *testing.T) {
	Remote := &McpRemote{
		Transport: util.PtrString(""),
		Url:       util.PtrString(""),
		Headers:   []*KeyValue{},
	}
	queryMcpToolListRequest := &QueryMcpToolListRequest{
		McpId:  util.PtrString(""),
		Remote: Remote,
	}
	result := &QueryMcpToolListResponse{}
	result, err := AGENTWORKS_CLIENT.QueryMcpToolList(queryMcpToolListRequest)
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
func TestClient_QueryModelList(t *testing.T) {
	queryModelListRequest := &QueryModelListRequest{
		Source:          util.PtrString(""),
		ModelNamePrefix: util.PtrString(""),
		PageNo:          util.PtrInt32(int32(0)),
		PageSize:        util.PtrInt32(int32(0)),
	}
	result := &QueryModelListResponse{}
	result, err := AGENTWORKS_CLIENT.QueryModelList(queryModelListRequest)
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
func TestClient_QuerySessionList(t *testing.T) {
	querySessionListRequest := &QuerySessionListRequest{
		SessionId: util.PtrString(""),
		AgentId:   util.PtrString(""),
		ActorId:   util.PtrString(""),
		Status:    []*string{},
		PageNo:    util.PtrInt32(int32(0)),
		PageSize:  util.PtrInt32(int32(0)),
	}
	result := &QuerySessionListResponse{}
	result, err := AGENTWORKS_CLIENT.QuerySessionList(querySessionListRequest)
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
func TestClient_SubscribeSessionEvents(t *testing.T) {
	subscribeSessionEventsRequest := &SubscribeSessionEventsRequest{
		SessionId: util.PtrString(""),
		Text:      util.PtrString(""),
		EnvVars:   nil,
		FileIds:   []*string{},
	}
	result, err := AGENTWORKS_CLIENT.SubscribeSessionEvents(subscribeSessionEventsRequest)
	if result != nil {
		defer result.Close()
	}
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_SynchronizeMessageSending(t *testing.T) {
	synchronizeMessageSendingRequest := &SynchronizeMessageSendingRequest{
		SessionId: util.PtrString(""),
		Text:      util.PtrString(""),
		EnvVars:   nil,
		FileIds:   []*string{},
	}
	result := &SynchronizeMessageSendingResponse{}
	result, err := AGENTWORKS_CLIENT.SynchronizeMessageSending(synchronizeMessageSendingRequest)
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
func TestClient_UpdateAgent(t *testing.T) {
	Metadata := &Metadata{
		Name:        util.PtrString(""),
		Description: util.PtrString(""),
	}
	Spec := &Spec{
		HarnessType:    util.PtrString(""),
		HarnessVersion: util.PtrString(""),
		Model: &Model{
			ModelId: util.PtrString(""),
			Params: &ModelParams{
				Temperature: util.PtrFloat64(float64(0)),
				TopP:        util.PtrFloat64(float64(0)),
			},
		},
		SystemPrompt: util.PtrString(""),
		Skills:       []*string{},
		SetupScript:  util.PtrString(""),
		Capabilities: []*string{},
		Limits: &Limits{
			MaxLifetime: util.PtrString(""),
			IdleTimeout: util.PtrString(""),
			MaxTurns:    util.PtrInt32(int32(0)),
		},
		Network: &Network{
			AllowInternetAccess: util.PtrBool(false),
			AllowOut:            []*string{},
			DenyOut:             []*string{},
			CrossVpc: &CrossVPC{
				VpcId:           util.PtrString(""),
				SubnetId:        util.PtrString(""),
				SecurityGroupId: util.PtrString(""),
				RouteAllTraffic: util.PtrBool(false),
			},
		},
		MemorySpaces: []*MemorySpaceBinding{},
		McpServers:   []*string{},
		HarnessConfig: &HarnessConfig{
			Tools: &ToolsConfig{
				Builtin: []*string{},
				Deny:    []*string{},
				Bash:    nil,
			},
		},
	}
	updateAgentRequest := &UpdateAgentRequest{
		AgentId:  util.PtrString(""),
		Metadata: Metadata,
		Spec:     Spec,
	}
	result := &UpdateAgentResponse{}
	result, err := AGENTWORKS_CLIENT.UpdateAgent(updateAgentRequest)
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
func TestClient_UpdateMcp(t *testing.T) {
	Remote := &McpRemote{
		Transport: util.PtrString(""),
		Url:       util.PtrString(""),
		Headers:   []*KeyValue{},
	}
	Local := &McpLocal{
		Command: util.PtrString(""),
		Args:    []*string{},
		Env:     []*KeyValue{},
	}
	updateMcpRequest := &UpdateMcpRequest{
		McpId:       util.PtrString(""),
		Version:     util.PtrInt64(int64(0)),
		Description: util.PtrString(""),
		Enabled:     util.PtrBool(false),
		Remote:      Remote,
		Local:       Local,
	}
	result := &UpdateMcpResponse{}
	result, err := AGENTWORKS_CLIENT.UpdateMcp(updateMcpRequest)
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
func TestClient_UpdateModelService(t *testing.T) {
	updateModelServiceRequest := &UpdateModelServiceRequest{
		ServiceId:         util.PtrString(""),
		DownstreamModelId: util.PtrString(""),
		BaseURL:           util.PtrString(""),
		ApiKey:            util.PtrString(""),
		ContextWindow:     util.PtrInt32(int32(0)),
		MaxOutput:         util.PtrInt32(int32(0)),
	}
	result := &UpdateModelServiceResponse{}
	result, err := AGENTWORKS_CLIENT.UpdateModelService(updateModelServiceRequest)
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
func TestClient_UploadFile(t *testing.T) {
	uploadFileRequest := &UploadFileRequest{
		File: nil,
	}
	result := &UploadFileResponse{}
	result, err := AGENTWORKS_CLIENT.UploadFile(uploadFileRequest)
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
