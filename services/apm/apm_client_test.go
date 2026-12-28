package apm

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
	APM_CLIENT *Client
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
	APM_CLIENT, _ = NewClient(confObj.AK, confObj.SK, confObj.Endpoint)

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

func TestClient_AddAnnotationQueueItems(t *testing.T) {
	addAnnotationQueueItemsRequest := &AddAnnotationQueueItemsRequest{
		QueueId:    util.PtrString(""),
		ObjectType: util.PtrString(""),
		Items:      []*AnnotationTrace{},
	}
	result := &AddAnnotationQueueItemsResponse{}
	result, err := APM_CLIENT.AddAnnotationQueueItems(addAnnotationQueueItemsRequest)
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
func TestClient_ApmCreateAlarmPolicy(t *testing.T) {
	Target := &AlarmTarget{
		ApmType:  util.PtrString(""),
		Tags:     []*Tag{},
		Services: []*string{},
	}
	Rule := &AlarmRule{
		Operator:        util.PtrString(""),
		Rules:           []*AlarmRule{},
		Metric:          util.PtrString(""),
		WindowInSeconds: util.PtrInt32(int32(0)),
		Aggregate:       util.PtrString(""),
		DisplayValue:    util.PtrFloat32(float32(0)),
		DisplayUnit:     util.PtrString(""),
	}
	apmCreateAlarmPolicyRequest := &ApmCreateAlarmPolicyRequest{
		Name:                                 util.PtrString(""),
		State:                                util.PtrString(""),
		Target:                               Target,
		MetricKind:                           util.PtrString(""),
		Rule:                                 Rule,
		Filters:                              []*AlarmFilter{},
		PendingCount:                         util.PtrInt32(int32(0)),
		RenotifyIntervalInMinutes:            util.PtrInt32(int32(0)),
		RenotifyCount:                        util.PtrInt32(int32(0)),
		NotifyRecovery:                       util.PtrBool(false),
		OnMissingData:                        util.PtrString(""),
		NoDataNotifyPendingIntervalInMinutes: util.PtrInt32(int32(0)),
		Level:                                util.PtrString(""),
		Actions:                              []*AlarmAction{},
	}
	result := &ApmCreateAlarmPolicyResponse{}
	result, err := APM_CLIENT.ApmCreateAlarmPolicy(apmCreateAlarmPolicyRequest)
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
func TestClient_ApmDeleteAlarmPolicy(t *testing.T) {
	apmDeleteAlarmPolicyRequest := &ApmDeleteAlarmPolicyRequest{
		Ids: []*string{},
	}
	result := &ApmDeleteAlarmPolicyResponse{}
	result, err := APM_CLIENT.ApmDeleteAlarmPolicy(apmDeleteAlarmPolicyRequest)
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
func TestClient_ApmDescribeAlarm(t *testing.T) {
	apmDescribeAlarmRequest := &ApmDescribeAlarmRequest{
		Id: util.PtrString(""),
	}
	result := &ApmDescribeAlarmResponse{}
	result, err := APM_CLIENT.ApmDescribeAlarm(apmDescribeAlarmRequest)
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
func TestClient_ApmDescribeAlarmMetrics(t *testing.T) {
	apmDescribeAlarmMetricsRequest := &ApmDescribeAlarmMetricsRequest{
		Locale: util.PtrString(""),
		Id:     util.PtrString(""),
	}
	result := &ApmDescribeAlarmMetricsResponse{}
	result, err := APM_CLIENT.ApmDescribeAlarmMetrics(apmDescribeAlarmMetricsRequest)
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
func TestClient_ApmDescribeAlarmPolicies(t *testing.T) {
	apmDescribeAlarmPoliciesRequest := &ApmDescribeAlarmPoliciesRequest{
		PolicyName: util.PtrString(""),
		PolicyId:   util.PtrString(""),
		State:      util.PtrString(""),
		Level:      util.PtrString(""),
		MetricKind: util.PtrString(""),
		OrderBy:    util.PtrString(""),
		Order:      util.PtrString(""),
		PageNo:     util.PtrInt32(int32(0)),
		PageSize:   util.PtrInt32(int32(0)),
	}
	result := &ApmDescribeAlarmPoliciesResponse{}
	result, err := APM_CLIENT.ApmDescribeAlarmPolicies(apmDescribeAlarmPoliciesRequest)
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
func TestClient_ApmDescribeAlarmPolicy(t *testing.T) {
	apmDescribeAlarmPolicyRequest := &ApmDescribeAlarmPolicyRequest{
		Id: util.PtrString(""),
	}
	result := &ApmDescribeAlarmPolicyResponse{}
	result, err := APM_CLIENT.ApmDescribeAlarmPolicy(apmDescribeAlarmPolicyRequest)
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
func TestClient_ApmDescribeAlarms(t *testing.T) {
	apmDescribeAlarmsRequest := &ApmDescribeAlarmsRequest{
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		PolicyName:    util.PtrString(""),
		Level:         util.PtrString(""),
		MetricKind:    util.PtrString(""),
		State:         util.PtrString(""),
		OrderBy:       util.PtrString(""),
		Order:         util.PtrString(""),
		PageNo:        util.PtrInt32(int32(0)),
		PageSize:      util.PtrInt32(int32(0)),
	}
	result := &ApmDescribeAlarmsResponse{}
	result, err := APM_CLIENT.ApmDescribeAlarms(apmDescribeAlarmsRequest)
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
func TestClient_ApmExportAlarmPolicies(t *testing.T) {
	apmExportAlarmPoliciesRequest := &ApmExportAlarmPoliciesRequest{
		PolicyName: util.PtrString(""),
		PolicyIds:  []*string{},
		State:      util.PtrString(""),
		Level:      util.PtrString(""),
		MetricKind: util.PtrString(""),
		Scope:      util.PtrString(""),
		NotifyId:   util.PtrString(""),
		Format:     util.PtrString(""),
	}
	result := &ApmExportAlarmPoliciesResponse{}
	result, err := APM_CLIENT.ApmExportAlarmPolicies(apmExportAlarmPoliciesRequest)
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
func TestClient_ApmUpdateAlarmPolicy(t *testing.T) {
	Target := &AlarmTarget{
		ApmType:  util.PtrString(""),
		Tags:     []*Tag{},
		Services: []*string{},
	}
	Rule := &AlarmRule{
		Operator:        util.PtrString(""),
		Rules:           []*AlarmRule{},
		Metric:          util.PtrString(""),
		WindowInSeconds: util.PtrInt32(int32(0)),
		Aggregate:       util.PtrString(""),
		DisplayValue:    util.PtrFloat32(float32(0)),
		DisplayUnit:     util.PtrString(""),
	}
	apmUpdateAlarmPolicyRequest := &ApmUpdateAlarmPolicyRequest{
		Id:                                   util.PtrString(""),
		Name:                                 util.PtrString(""),
		Target:                               Target,
		MetricKind:                           util.PtrString(""),
		Rule:                                 Rule,
		Filters:                              []*AlarmFilter{},
		PendingCount:                         util.PtrInt32(int32(0)),
		RenotifyIntervalInMinutes:            util.PtrInt32(int32(0)),
		RenotifyCount:                        util.PtrInt32(int32(0)),
		NotifyRecovery:                       util.PtrBool(false),
		OnMissingData:                        util.PtrString(""),
		NoDataNotifyPendingIntervalInMinutes: util.PtrInt32(int32(0)),
		Level:                                util.PtrString(""),
		Actions:                              []*AlarmAction{},
	}
	result := &ApmUpdateAlarmPolicyResponse{}
	result, err := APM_CLIENT.ApmUpdateAlarmPolicy(apmUpdateAlarmPolicyRequest)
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
func TestClient_ApmUpdateAlarmPolicyAction(t *testing.T) {
	apmUpdateAlarmPolicyActionRequest := &ApmUpdateAlarmPolicyActionRequest{
		Id:      util.PtrString(""),
		Actions: []*AlarmAction{},
	}
	result := &ApmUpdateAlarmPolicyActionResponse{}
	result, err := APM_CLIENT.ApmUpdateAlarmPolicyAction(apmUpdateAlarmPolicyActionRequest)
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
func TestClient_ApmUpdateAlarmPolicyState(t *testing.T) {
	apmUpdateAlarmPolicyStateRequest := &ApmUpdateAlarmPolicyStateRequest{
		Ids:   []*string{},
		State: util.PtrString(""),
	}
	result := &ApmUpdateAlarmPolicyStateResponse{}
	result, err := APM_CLIENT.ApmUpdateAlarmPolicyState(apmUpdateAlarmPolicyStateRequest)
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
func TestClient_BindServiceTag(t *testing.T) {
	bindServiceTagRequest := &BindServiceTagRequest{
		ServiceName: util.PtrString(""),
		ServiceId:   util.PtrString(""),
		Tags:        []*Tag{},
	}
	result := &BindServiceTagResponse{}
	result, err := APM_CLIENT.BindServiceTag(bindServiceTagRequest)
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
func TestClient_CompareExperimentResults(t *testing.T) {
	compareExperimentResultsRequest := &CompareExperimentResultsRequest{
		BaseExperimentRunId:    util.PtrString(""),
		CompareExprimentRunIds: []*string{},
		State:                  util.PtrString(""),
		EvaluationState:        util.PtrString(""),
		EvaluationResults:      []*ExperimentScoreRange{},
		EvaluationResultsDelta: []*ExperimentScoreDelta{},
		DatasetRecords:         []*Filter{},
		PageNo:                 util.PtrInt32(int32(0)),
		PageSize:               util.PtrInt32(int32(0)),
		DatasetRecordId:        util.PtrString(""),
	}
	result := &CompareExperimentResultsResponse{}
	result, err := APM_CLIENT.CompareExperimentResults(compareExperimentResultsRequest)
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
func TestClient_CopyDatasetRecords(t *testing.T) {
	copyDatasetRecordsRequest := &CopyDatasetRecordsRequest{
		SourceDatasetId:  util.PtrString(""),
		TargetDatasetIds: []*string{},
		RecordIds:        []*string{},
		Query:            util.PtrString(""),
	}
	result := &CopyDatasetRecordsResponse{}
	result, err := APM_CLIENT.CopyDatasetRecords(copyDatasetRecordsRequest)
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
func TestClient_CreateAgentApi(t *testing.T) {
	PrivateNetwork := &AgentApiPrivateNetwork{
		Region: util.PtrString(""),
		VpcId:  util.PtrString(""),
	}
	createAgentApiRequest := &CreateAgentApiRequest{
		Name:                 util.PtrString(""),
		Description:          util.PtrString(""),
		Endpoint:             util.PtrString(""),
		NetworkType:          util.PtrString(""),
		PrivateNetwork:       PrivateNetwork,
		Headers:              []*AgentApiHeader{},
		MaxRequestsPerSecond: util.PtrInt64(int64(0)),
		TimeoutMilliSeconds:  util.PtrInt64(int64(0)),
		MaxRetries:           util.PtrInt64(int64(0)),
	}
	result := &CreateAgentApiResponse{}
	result, err := APM_CLIENT.CreateAgentApi(createAgentApiRequest)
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
func TestClient_CreateAnnotationQueue(t *testing.T) {
	createAnnotationQueueRequest := &CreateAnnotationQueueRequest{
		Name:                         util.PtrString(""),
		Description:                  util.PtrString(""),
		ScoreConfigIds:               []*string{},
		RequiredScoreConfigIds:       []*string{},
		ReasonEnabledScoreConfigIds:  []*string{},
		ReasonRequiredScoreConfigIds: []*string{},
	}
	result := &CreateAnnotationQueueResponse{}
	result, err := APM_CLIENT.CreateAnnotationQueue(createAnnotationQueueRequest)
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
func TestClient_CreateDataset(t *testing.T) {
	Pipeline := &CreatePipelineReq{
		Name:           util.PtrString(""),
		Granule:        util.PtrString(""),
		ServiceNames:   []*string{},
		Query:          util.PtrString(""),
		Mode:           util.PtrString(""),
		BeginTimestamp: util.PtrString(""),
		EndTimestamp:   util.PtrString(""),
		ColumnMapping: &Mapping{
			Input:          []*string{},
			ExpectedOutput: []*string{},
			Metadata:       []*string{},
		},
	}
	createDatasetRequest := &CreateDatasetRequest{
		Name:        util.PtrString(""),
		Description: util.PtrString(""),
		Pipeline:    Pipeline,
	}
	result := &CreateDatasetResponse{}
	result, err := APM_CLIENT.CreateDataset(createDatasetRequest)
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
func TestClient_CreateDatasetRecords(t *testing.T) {
	createDatasetRecordsRequest := &CreateDatasetRecordsRequest{
		DatasetIds: []*string{},
		Records:    []*DatasetRecord{},
	}
	result := &CreateDatasetRecordsResponse{}
	result, err := APM_CLIENT.CreateDatasetRecords(createDatasetRecordsRequest)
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
func TestClient_CreateEvaluationLLMApi(t *testing.T) {
	createEvaluationLLMApiRequest := &CreateEvaluationLLMApiRequest{
		Name:                    util.PtrString(""),
		Description:             util.PtrString(""),
		Protocol:                util.PtrString(""),
		Endpoint:                util.PtrString(""),
		ApiKey:                  util.PtrString(""),
		ModelName:               util.PtrString(""),
		TimeoutSeconds:          util.PtrFloat64(float64(0)),
		MaxPromptTokenCount:     util.PtrInt32(int32(0)),
		MaxCompletionTokenCount: util.PtrInt32(int32(0)),
	}
	result := &CreateEvaluationLLMApiResponse{}
	result, err := APM_CLIENT.CreateEvaluationLLMApi(createEvaluationLLMApiRequest)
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
func TestClient_CreateEvaluationRun(t *testing.T) {
	RunStrategy := &EvalRunStrategy{
		Mode:                util.PtrString(""),
		SampleRate:          util.PtrFloat64(float64(0)),
		TotalSampleCount:    util.PtrInt32(int32(0)),
		SampleCount:         util.PtrInt32(int32(0)),
		SamplePeriodSeconds: util.PtrInt32(int32(0)),
		BeginTimestamp:      util.PtrString(""),
		EndTimestamp:        util.PtrString(""),
	}
	createEvaluationRunRequest := &CreateEvaluationRunRequest{
		Name:                 util.PtrString(""),
		EvaluationStrategyId: util.PtrString(""),
		LlmApiId:             util.PtrString(""),
		RunStrategy:          RunStrategy,
	}
	result := &CreateEvaluationRunResponse{}
	result, err := APM_CLIENT.CreateEvaluationRun(createEvaluationRunRequest)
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
func TestClient_CreateEvaluationStrategy(t *testing.T) {
	Datasource := &EvalDatasource{
		Granule:                   util.PtrString(""),
		SessionIdleTimeoutSeconds: util.PtrInt32(int32(0)),
		Services:                  []*string{},
		Filter:                    util.PtrString(""),
		FilterTarget:              util.PtrString(""),
	}
	createEvaluationStrategyRequest := &CreateEvaluationStrategyRequest{
		Name:        util.PtrString(""),
		Description: util.PtrString(""),
		Datasource:  Datasource,
		Evaluators:  []*EvaluatorReference{},
	}
	result := &CreateEvaluationStrategyResponse{}
	result, err := APM_CLIENT.CreateEvaluationStrategy(createEvaluationStrategyRequest)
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
func TestClient_CreateEvaluator(t *testing.T) {
	Judgement := &EvalJudgementRequest{
		Prompt:   util.PtrString(""),
		SkillIds: []*string{},
		Code: &EvalCode{
			Language:       util.PtrString(""),
			Source:         util.PtrString(""),
			TimeoutSeconds: util.PtrInt32(int32(0)),
		},
		Score: &EvalScoreField{
			DataType:    util.PtrString(""),
			Min:         util.PtrFloat64(float64(0)),
			Max:         util.PtrFloat64(float64(0)),
			EnumValues:  []*string{},
			MultiSelect: util.PtrBool(false),
			Rule:        util.PtrString(""),
		},
	}
	createEvaluatorRequest := &CreateEvaluatorRequest{
		Name:        util.PtrString(""),
		Description: util.PtrString(""),
		Tags:        []*string{},
		Method:      util.PtrString(""),
		Granules:    []*string{},
		Judgement:   Judgement,
	}
	result := &CreateEvaluatorResponse{}
	result, err := APM_CLIENT.CreateEvaluator(createEvaluatorRequest)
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
func TestClient_CreateExperimentRun(t *testing.T) {
	Target := &ExperimentTarget{
		Agent: &ExperimentAgent{
			Id:      util.PtrString(""),
			Method:  util.PtrString(""),
			Headers: nil,
			Body:    util.PtrString(""),
		},
		Llm: &ExperimentLLM{
			Id: util.PtrString(""),
			ModelParameters: &ExperimentModelParameters{
				Temperature:      util.PtrFloat64(float64(0)),
				TopP:             util.PtrFloat64(float64(0)),
				PresencePenalty:  util.PtrFloat64(float64(0)),
				FrequencyPenalty: util.PtrFloat64(float64(0)),
				MaxTokens:        util.PtrInt32(int32(0)),
				TopK:             util.PtrInt32(int32(0)),
				StopSequences:    []*string{},
			},
			PromptTemplate: []*PromptMessage{},
		},
	}
	createExperimentRunRequest := &CreateExperimentRunRequest{
		ExperimentStrategyId: util.PtrString(""),
		Name:                 util.PtrString(""),
		ExecuteType:          util.PtrString(""),
		Target:               Target,
	}
	result := &CreateExperimentRunResponse{}
	result, err := APM_CLIENT.CreateExperimentRun(createExperimentRunRequest)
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
func TestClient_CreateExperimentStrategy(t *testing.T) {
	Evaluation := &ExperimentStrategyEvaluationRequest{
		Evaluators: []*EvaluatorReference{},
		LlmApiId:   util.PtrString(""),
	}
	createExperimentStrategyRequest := &CreateExperimentStrategyRequest{
		Name:        util.PtrString(""),
		Description: util.PtrString(""),
		DatasetId:   util.PtrString(""),
		Evaluation:  Evaluation,
	}
	result := &CreateExperimentStrategyResponse{}
	result, err := APM_CLIENT.CreateExperimentStrategy(createExperimentStrategyRequest)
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
func TestClient_CreateScoreConfig(t *testing.T) {
	createScoreConfigRequest := &CreateScoreConfigRequest{
		Name:        util.PtrString(""),
		DataType:    util.PtrString(""),
		EnumValues:  []*string{},
		MultiSelect: util.PtrBool(false),
		Min:         util.PtrFloat64(float64(0)),
		Max:         util.PtrFloat64(float64(0)),
		Description: util.PtrString(""),
		Rule:        util.PtrString(""),
	}
	result := &CreateScoreConfigResponse{}
	result, err := APM_CLIENT.CreateScoreConfig(createScoreConfigRequest)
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
func TestClient_CreateSkill(t *testing.T) {
	createSkillRequest := &CreateSkillRequest{
		Name:        util.PtrString(""),
		Description: util.PtrString(""),
		File:        nil,
	}
	result := &CreateSkillResponse{}
	result, err := APM_CLIENT.CreateSkill(createSkillRequest)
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
func TestClient_DeleteAgentApi(t *testing.T) {
	deleteAgentApiRequest := &DeleteAgentApiRequest{
		Id: util.PtrString(""),
	}
	result := &DeleteAgentApiResponse{}
	result, err := APM_CLIENT.DeleteAgentApi(deleteAgentApiRequest)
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
func TestClient_DeleteAnnotationQueue(t *testing.T) {
	deleteAnnotationQueueRequest := &DeleteAnnotationQueueRequest{
		QueueId: util.PtrString(""),
	}
	result := &DeleteAnnotationQueueResponse{}
	result, err := APM_CLIENT.DeleteAnnotationQueue(deleteAnnotationQueueRequest)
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
func TestClient_DeleteAnnotationQueueItems(t *testing.T) {
	deleteAnnotationQueueItemsRequest := &DeleteAnnotationQueueItemsRequest{
		QueueId: util.PtrString(""),
		ItemIds: []*string{},
	}
	result := &DeleteAnnotationQueueItemsResponse{}
	result, err := APM_CLIENT.DeleteAnnotationQueueItems(deleteAnnotationQueueItemsRequest)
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
func TestClient_DeleteDataset(t *testing.T) {
	deleteDatasetRequest := &DeleteDatasetRequest{
		Id: util.PtrString(""),
	}
	result := &DeleteDatasetResponse{}
	result, err := APM_CLIENT.DeleteDataset(deleteDatasetRequest)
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
func TestClient_DeleteDatasetRecords(t *testing.T) {
	deleteDatasetRecordsRequest := &DeleteDatasetRecordsRequest{
		Id:        util.PtrString(""),
		RecordIds: []*string{},
	}
	result := &DeleteDatasetRecordsResponse{}
	result, err := APM_CLIENT.DeleteDatasetRecords(deleteDatasetRecordsRequest)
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
func TestClient_DeleteEvaluationLLMApi(t *testing.T) {
	deleteEvaluationLLMApiRequest := &DeleteEvaluationLLMApiRequest{
		Id: util.PtrString(""),
	}
	result := &DeleteEvaluationLLMApiResponse{}
	result, err := APM_CLIENT.DeleteEvaluationLLMApi(deleteEvaluationLLMApiRequest)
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
func TestClient_DeleteEvaluationStrategy(t *testing.T) {
	deleteEvaluationStrategyRequest := &DeleteEvaluationStrategyRequest{
		Id: util.PtrString(""),
	}
	result := &DeleteEvaluationStrategyResponse{}
	result, err := APM_CLIENT.DeleteEvaluationStrategy(deleteEvaluationStrategyRequest)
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
func TestClient_DeleteEvaluator(t *testing.T) {
	deleteEvaluatorRequest := &DeleteEvaluatorRequest{
		Id: util.PtrString(""),
	}
	result := &DeleteEvaluatorResponse{}
	result, err := APM_CLIENT.DeleteEvaluator(deleteEvaluatorRequest)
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
func TestClient_DeleteExperimentRuns(t *testing.T) {
	deleteExperimentRunsRequest := &DeleteExperimentRunsRequest{
		Ids: []*string{},
	}
	result := &DeleteExperimentRunsResponse{}
	result, err := APM_CLIENT.DeleteExperimentRuns(deleteExperimentRunsRequest)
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
func TestClient_DeleteExperimentStrategy(t *testing.T) {
	deleteExperimentStrategyRequest := &DeleteExperimentStrategyRequest{
		Id: util.PtrString(""),
	}
	result := &DeleteExperimentStrategyResponse{}
	result, err := APM_CLIENT.DeleteExperimentStrategy(deleteExperimentStrategyRequest)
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
func TestClient_DeletePipelines(t *testing.T) {
	deletePipelinesRequest := &DeletePipelinesRequest{
		Ids: []*string{},
	}
	result := &DeletePipelinesResponse{}
	result, err := APM_CLIENT.DeletePipelines(deletePipelinesRequest)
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
func TestClient_DeleteServices(t *testing.T) {
	deleteServicesRequest := &DeleteServicesRequest{
		ServiceNames: []*string{},
	}
	result := &DeleteServicesResponse{}
	result, err := APM_CLIENT.DeleteServices(deleteServicesRequest)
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
func TestClient_DeleteSkill(t *testing.T) {
	deleteSkillRequest := &DeleteSkillRequest{
		Id: util.PtrString(""),
	}
	result := &DeleteSkillResponse{}
	result, err := APM_CLIENT.DeleteSkill(deleteSkillRequest)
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
func TestClient_DescribeAgentApi(t *testing.T) {
	describeAgentApiRequest := &DescribeAgentApiRequest{
		Id: util.PtrString(""),
	}
	result := &DescribeAgentApiResponse{}
	result, err := APM_CLIENT.DescribeAgentApi(describeAgentApiRequest)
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
func TestClient_DescribeAgentApis(t *testing.T) {
	describeAgentApisRequest := &DescribeAgentApisRequest{
		Name:     util.PtrString(""),
		OrderBy:  util.PtrString(""),
		Order:    util.PtrString(""),
		PageNo:   util.PtrInt32(int32(0)),
		PageSize: util.PtrInt32(int32(0)),
	}
	result := &DescribeAgentApisResponse{}
	result, err := APM_CLIENT.DescribeAgentApis(describeAgentApisRequest)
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
func TestClient_DescribeAgentMetricData(t *testing.T) {
	describeAgentMetricDataRequest := &DescribeAgentMetricDataRequest{
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		Metrics:       []*Metric{},
		Filters:       []*Filter{},
		GroupBy:       []*string{},
		PeriodSeconds: util.PtrInt32(int32(0)),
		OrderBy:       util.PtrString(""),
		Order:         util.PtrString(""),
		Limit:         util.PtrInt32(int32(0)),
	}
	result := &DescribeAgentMetricDataResponse{}
	result, err := APM_CLIENT.DescribeAgentMetricData(describeAgentMetricDataRequest)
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
func TestClient_DescribeAnnotation(t *testing.T) {
	describeAnnotationRequest := &DescribeAnnotationRequest{
		TraceId: util.PtrString(""),
	}
	result := &DescribeAnnotationResponse{}
	result, err := APM_CLIENT.DescribeAnnotation(describeAnnotationRequest)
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
func TestClient_DescribeAnnotationQueue(t *testing.T) {
	describeAnnotationQueueRequest := &DescribeAnnotationQueueRequest{
		QueueId: util.PtrString(""),
	}
	result := &DescribeAnnotationQueueResponse{}
	result, err := APM_CLIENT.DescribeAnnotationQueue(describeAnnotationQueueRequest)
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
func TestClient_DescribeAnnotationQueueAnnotators(t *testing.T) {
	describeAnnotationQueueAnnotatorsRequest := &DescribeAnnotationQueueAnnotatorsRequest{
		QueueId: util.PtrString(""),
	}
	result := &DescribeAnnotationQueueAnnotatorsResponse{}
	result, err := APM_CLIENT.DescribeAnnotationQueueAnnotators(describeAnnotationQueueAnnotatorsRequest)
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
func TestClient_DescribeAnnotationQueueItems(t *testing.T) {
	describeAnnotationQueueItemsRequest := &DescribeAnnotationQueueItemsRequest{
		QueueId:               util.PtrString(""),
		Status:                util.PtrString(""),
		TraceIds:              []*string{},
		Annotator:             util.PtrString(""),
		InputOutputKeyword:    util.PtrString(""),
		MinNormalizedScoreAvg: util.PtrFloat64(float64(0)),
		MaxNormalizedScoreAvg: util.PtrFloat64(float64(0)),
		ScoreFilters:          []*AnnotationScoreFilter{},
		OrderBy:               util.PtrString(""),
		Order:                 util.PtrString(""),
		PageNo:                util.PtrInt32(int32(0)),
		PageSize:              util.PtrInt32(int32(0)),
	}
	result := &DescribeAnnotationQueueItemsResponse{}
	result, err := APM_CLIENT.DescribeAnnotationQueueItems(describeAnnotationQueueItemsRequest)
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
func TestClient_DescribeAnnotationQueues(t *testing.T) {
	describeAnnotationQueuesRequest := &DescribeAnnotationQueuesRequest{
		QueueId:        util.PtrString(""),
		Name:           util.PtrString(""),
		ScoreConfigIds: []*string{},
		OrderBy:        util.PtrString(""),
		Order:          util.PtrString(""),
		PageNo:         util.PtrInt32(int32(0)),
		PageSize:       util.PtrInt32(int32(0)),
	}
	result := &DescribeAnnotationQueuesResponse{}
	result, err := APM_CLIENT.DescribeAnnotationQueues(describeAnnotationQueuesRequest)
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
func TestClient_DescribeDataset(t *testing.T) {
	describeDatasetRequest := &DescribeDatasetRequest{
		Id: util.PtrString(""),
	}
	result := &DescribeDatasetResponse{}
	result, err := APM_CLIENT.DescribeDataset(describeDatasetRequest)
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
func TestClient_DescribeDatasetRecords(t *testing.T) {
	describeDatasetRecordsRequest := &DescribeDatasetRecordsRequest{
		Id:     util.PtrString(""),
		Query:  util.PtrString(""),
		Limit:  util.PtrInt32(int32(0)),
		Marker: util.PtrString(""),
	}
	result := &DescribeDatasetRecordsResponse{}
	result, err := APM_CLIENT.DescribeDatasetRecords(describeDatasetRecordsRequest)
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
func TestClient_DescribeDatasets(t *testing.T) {
	describeDatasetsRequest := &DescribeDatasetsRequest{
		Name:     util.PtrString(""),
		OrderBy:  util.PtrString(""),
		Order:    util.PtrString(""),
		PageNo:   util.PtrInt32(int32(0)),
		PageSize: util.PtrInt32(int32(0)),
	}
	result := &DescribeDatasetsResponse{}
	result, err := APM_CLIENT.DescribeDatasets(describeDatasetsRequest)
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
func TestClient_DescribeDatasourceSchemas(t *testing.T) {
	result := &DescribeDatasourceSchemasResponse{}
	result, err := APM_CLIENT.DescribeDatasourceSchemas()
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
func TestClient_DescribeDbStatement(t *testing.T) {
	describeDbStatementRequest := &DescribeDbStatementRequest{
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		Service:       util.PtrString(""),
		Statements:    []*StatementQuery{},
	}
	result := &DescribeDbStatementResponse{}
	result, err := APM_CLIENT.DescribeDbStatement(describeDbStatementRequest)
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
func TestClient_DescribeDefaultConfig(t *testing.T) {
	result := &DescribeDefaultConfigResponse{}
	result, err := APM_CLIENT.DescribeDefaultConfig()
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
func TestClient_DescribeDimensionValues(t *testing.T) {
	describeDimensionValuesRequest := &DescribeDimensionValuesRequest{
		Action:        util.PtrString(""),
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		DimensionKey:  util.PtrString(""),
		Filters:       []*Filter{},
	}
	result := &DescribeDimensionValuesResponse{}
	result, err := APM_CLIENT.DescribeDimensionValues(describeDimensionValuesRequest)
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
func TestClient_DescribeEnv(t *testing.T) {
	result := &DescribeEnvResponse{}
	result, err := APM_CLIENT.DescribeEnv()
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
func TestClient_DescribeEvaluationLLMApi(t *testing.T) {
	describeEvaluationLLMApiRequest := &DescribeEvaluationLLMApiRequest{
		Id: util.PtrString(""),
	}
	result := &DescribeEvaluationLLMApiResponse{}
	result, err := APM_CLIENT.DescribeEvaluationLLMApi(describeEvaluationLLMApiRequest)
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
func TestClient_DescribeEvaluationLLMApis(t *testing.T) {
	describeEvaluationLLMApisRequest := &DescribeEvaluationLLMApisRequest{
		Name:      util.PtrString(""),
		Source:    util.PtrString(""),
		ModelName: util.PtrString(""),
		OrderBy:   util.PtrString(""),
		Order:     util.PtrString(""),
		PageNo:    util.PtrInt32(int32(0)),
		PageSize:  util.PtrInt32(int32(0)),
	}
	result := &DescribeEvaluationLLMApisResponse{}
	result, err := APM_CLIENT.DescribeEvaluationLLMApis(describeEvaluationLLMApisRequest)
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
func TestClient_DescribeEvaluationResult(t *testing.T) {
	describeEvaluationResultRequest := &DescribeEvaluationResultRequest{
		Id: util.PtrString(""),
	}
	result := &DescribeEvaluationResultResponse{}
	result, err := APM_CLIENT.DescribeEvaluationResult(describeEvaluationResultRequest)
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
func TestClient_DescribeEvaluationResultGroups(t *testing.T) {
	describeEvaluationResultGroupsRequest := &DescribeEvaluationResultGroupsRequest{
		EvaluationRunId:       util.PtrString(""),
		Service:               util.PtrString(""),
		EvaluatorName:         util.PtrString(""),
		SessionId:             util.PtrString(""),
		TraceId:               util.PtrString(""),
		DatasetRecordId:       util.PtrString(""),
		DataInput:             util.PtrString(""),
		ScoreValues:           []*string{},
		State:                 util.PtrString(""),
		BeginTimestamp:        util.PtrInt64(int64(0)),
		EndTimestamp:          util.PtrInt64(int64(0)),
		MinNormalizedScore:    util.PtrFloat64(float64(0)),
		MaxNormalizedScore:    util.PtrFloat64(float64(0)),
		MinNormalizedScoreAvg: util.PtrFloat64(float64(0)),
		MaxNormalizedScoreAvg: util.PtrFloat64(float64(0)),
		PageNo:                util.PtrInt32(int32(0)),
		PageSize:              util.PtrInt32(int32(0)),
	}
	result := &DescribeEvaluationResultGroupsResponse{}
	result, err := APM_CLIENT.DescribeEvaluationResultGroups(describeEvaluationResultGroupsRequest)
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
func TestClient_DescribeEvaluationResults(t *testing.T) {
	describeEvaluationResultsRequest := &DescribeEvaluationResultsRequest{
		EvaluationRunId:    util.PtrString(""),
		Service:            util.PtrString(""),
		EvaluatorName:      util.PtrString(""),
		SessionId:          util.PtrString(""),
		TraceId:            util.PtrString(""),
		DatasetRecordId:    util.PtrString(""),
		DataInput:          util.PtrString(""),
		ScoreValues:        []*string{},
		State:              util.PtrString(""),
		BeginTimestamp:     util.PtrInt64(int64(0)),
		EndTimestamp:       util.PtrInt64(int64(0)),
		MinNormalizedScore: util.PtrFloat64(float64(0)),
		MaxNormalizedScore: util.PtrFloat64(float64(0)),
		Limit:              util.PtrInt32(int32(0)),
		Marker:             util.PtrString(""),
	}
	result := &DescribeEvaluationResultsResponse{}
	result, err := APM_CLIENT.DescribeEvaluationResults(describeEvaluationResultsRequest)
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
func TestClient_DescribeEvaluationRun(t *testing.T) {
	describeEvaluationRunRequest := &DescribeEvaluationRunRequest{
		Id: util.PtrString(""),
	}
	result := &DescribeEvaluationRunResponse{}
	result, err := APM_CLIENT.DescribeEvaluationRun(describeEvaluationRunRequest)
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
func TestClient_DescribeEvaluationRunOverview(t *testing.T) {
	describeEvaluationRunOverviewRequest := &DescribeEvaluationRunOverviewRequest{
		EvaluationRunId: util.PtrString(""),
		BeginTimestamp:  util.PtrInt64(int64(0)),
		EndTimestamp:    util.PtrInt64(int64(0)),
	}
	result := &DescribeEvaluationRunOverviewResponse{}
	result, err := APM_CLIENT.DescribeEvaluationRunOverview(describeEvaluationRunOverviewRequest)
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
func TestClient_DescribeEvaluationRuns(t *testing.T) {
	describeEvaluationRunsRequest := &DescribeEvaluationRunsRequest{
		EvaluationStrategyId: util.PtrString(""),
		Name:                 util.PtrString(""),
		State:                util.PtrString(""),
		LlmApiIds:            []*string{},
		Mode:                 util.PtrString(""),
		OrderBy:              util.PtrString(""),
		Order:                util.PtrString(""),
		PageNo:               util.PtrInt32(int32(0)),
		PageSize:             util.PtrInt32(int32(0)),
	}
	result := &DescribeEvaluationRunsResponse{}
	result, err := APM_CLIENT.DescribeEvaluationRuns(describeEvaluationRunsRequest)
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
func TestClient_DescribeEvaluationStrategies(t *testing.T) {
	Datasource := &ListEvalStrategyDatasourceFilter{
		Granule: util.PtrString(""),
	}
	describeEvaluationStrategiesRequest := &DescribeEvaluationStrategiesRequest{
		Name:       util.PtrString(""),
		Datasource: Datasource,
		OrderBy:    util.PtrString(""),
		Order:      util.PtrString(""),
		PageNo:     util.PtrInt32(int32(0)),
		PageSize:   util.PtrInt32(int32(0)),
	}
	result := &DescribeEvaluationStrategiesResponse{}
	result, err := APM_CLIENT.DescribeEvaluationStrategies(describeEvaluationStrategiesRequest)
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
func TestClient_DescribeEvaluationStrategy(t *testing.T) {
	describeEvaluationStrategyRequest := &DescribeEvaluationStrategyRequest{
		Id: util.PtrString(""),
	}
	result := &DescribeEvaluationStrategyResponse{}
	result, err := APM_CLIENT.DescribeEvaluationStrategy(describeEvaluationStrategyRequest)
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
func TestClient_DescribeEvaluator(t *testing.T) {
	describeEvaluatorRequest := &DescribeEvaluatorRequest{
		Id: util.PtrString(""),
	}
	result := &DescribeEvaluatorResponse{}
	result, err := APM_CLIENT.DescribeEvaluator(describeEvaluatorRequest)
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
func TestClient_DescribeEvaluatorTags(t *testing.T) {
	describeEvaluatorTagsRequest := &DescribeEvaluatorTagsRequest{
		Name:          util.PtrString(""),
		EvaluatorName: util.PtrString(""),
		Source:        util.PtrString(""),
		PageNo:        util.PtrInt32(int32(0)),
		PageSize:      util.PtrInt32(int32(0)),
	}
	result := &DescribeEvaluatorTagsResponse{}
	result, err := APM_CLIENT.DescribeEvaluatorTags(describeEvaluatorTagsRequest)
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
func TestClient_DescribeEvaluators(t *testing.T) {
	describeEvaluatorsRequest := &DescribeEvaluatorsRequest{
		Name:       util.PtrString(""),
		Source:     util.PtrString(""),
		Tag:        util.PtrString(""),
		Granules:   []*string{},
		SkillIds:   []*string{},
		Method:     util.PtrString(""),
		ScoreTypes: util.PtrString(""),
		OrderBy:    util.PtrString(""),
		Order:      util.PtrString(""),
		PageNo:     util.PtrInt32(int32(0)),
		PageSize:   util.PtrInt32(int32(0)),
	}
	result := &DescribeEvaluatorsResponse{}
	result, err := APM_CLIENT.DescribeEvaluators(describeEvaluatorsRequest)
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
func TestClient_DescribeExceptions(t *testing.T) {
	describeExceptionsRequest := &DescribeExceptionsRequest{
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		Service:       util.PtrString(""),
		Exceptions:    []*ExceptionQuery{},
	}
	result := &DescribeExceptionsResponse{}
	result, err := APM_CLIENT.DescribeExceptions(describeExceptionsRequest)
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
func TestClient_DescribeExperimentResults(t *testing.T) {
	describeExperimentResultsRequest := &DescribeExperimentResultsRequest{
		ExperimentRunId:   util.PtrString(""),
		State:             util.PtrString(""),
		EvaluationState:   util.PtrString(""),
		EvaluationResults: []*ExperimentScoreRange{},
		DatasetRecords:    []*Filter{},
		Marker:            util.PtrString(""),
		DatasetRecordId:   util.PtrString(""),
	}
	result := &DescribeExperimentResultsResponse{}
	result, err := APM_CLIENT.DescribeExperimentResults(describeExperimentResultsRequest)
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
func TestClient_DescribeExperimentResultsStatistics(t *testing.T) {
	describeExperimentResultsStatisticsRequest := &DescribeExperimentResultsStatisticsRequest{
		ExperimentRunId: util.PtrString(""),
		EvaluatorId:     util.PtrString(""),
	}
	result := &DescribeExperimentResultsStatisticsResponse{}
	result, err := APM_CLIENT.DescribeExperimentResultsStatistics(describeExperimentResultsStatisticsRequest)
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
func TestClient_DescribeExperimentRun(t *testing.T) {
	describeExperimentRunRequest := &DescribeExperimentRunRequest{
		Id: util.PtrString(""),
	}
	result := &DescribeExperimentRunResponse{}
	result, err := APM_CLIENT.DescribeExperimentRun(describeExperimentRunRequest)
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
func TestClient_DescribeExperimentRuns(t *testing.T) {
	describeExperimentRunsRequest := &DescribeExperimentRunsRequest{
		ExperimentStrategyId: util.PtrString(""),
		ExecuteType:          util.PtrString(""),
		DatasetId:            util.PtrString(""),
		State:                util.PtrString(""),
		Name:                 util.PtrString(""),
		EvaluatorId:          util.PtrString(""),
		TargetLlmId:          util.PtrString(""),
		TargetAgentId:        util.PtrString(""),
		Ids:                  []*string{},
		BeginTimestamp:       util.PtrString(""),
		EndTimestamp:         util.PtrString(""),
		OrderBy:              util.PtrString(""),
		Order:                util.PtrString(""),
		PageNo:               util.PtrInt32(int32(0)),
		PageSize:             util.PtrInt32(int32(0)),
	}
	result := &DescribeExperimentRunsResponse{}
	result, err := APM_CLIENT.DescribeExperimentRuns(describeExperimentRunsRequest)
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
func TestClient_DescribeExperimentStrategies(t *testing.T) {
	describeExperimentStrategiesRequest := &DescribeExperimentStrategiesRequest{
		Name:               util.PtrString(""),
		DatasetId:          util.PtrString(""),
		EvaluationLlmApiId: util.PtrString(""),
		OrderBy:            util.PtrString(""),
		Order:              util.PtrString(""),
		PageNo:             util.PtrInt32(int32(0)),
		PageSize:           util.PtrInt32(int32(0)),
	}
	result := &DescribeExperimentStrategiesResponse{}
	result, err := APM_CLIENT.DescribeExperimentStrategies(describeExperimentStrategiesRequest)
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
func TestClient_DescribeExperimentStrategy(t *testing.T) {
	describeExperimentStrategyRequest := &DescribeExperimentStrategyRequest{
		Id: util.PtrString(""),
	}
	result := &DescribeExperimentStrategyResponse{}
	result, err := APM_CLIENT.DescribeExperimentStrategy(describeExperimentStrategyRequest)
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
func TestClient_DescribeExperimentStrategyStatistics(t *testing.T) {
	describeExperimentStrategyStatisticsRequest := &DescribeExperimentStrategyStatisticsRequest{
		Id:             util.PtrString(""),
		BeginTimestamp: util.PtrString(""),
		EndTimestamp:   util.PtrString(""),
	}
	result := &DescribeExperimentStrategyStatisticsResponse{}
	result, err := APM_CLIENT.DescribeExperimentStrategyStatistics(describeExperimentStrategyStatisticsRequest)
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
func TestClient_DescribeLLMDimensionValues(t *testing.T) {
	describeLLMDimensionValuesRequest := &DescribeLLMDimensionValuesRequest{
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		Key:           util.PtrString(""),
		Filters:       []*Filter{},
	}
	result := &DescribeLLMDimensionValuesResponse{}
	result, err := APM_CLIENT.DescribeLLMDimensionValues(describeLLMDimensionValuesRequest)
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
func TestClient_DescribeLLMMetricData(t *testing.T) {
	describeLLMMetricDataRequest := &DescribeLLMMetricDataRequest{
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		Metrics:       []*MetricQuery{},
		Filters:       []*Filter{},
		GroupBy:       []*string{},
		OrderBy:       util.PtrString(""),
		Order:         util.PtrString(""),
		Limit:         util.PtrInt32(int32(0)),
		PeriodSeconds: util.PtrInt32(int32(0)),
		Aggregate:     []*string{},
	}
	result := &DescribeLLMMetricDataResponse{}
	result, err := APM_CLIENT.DescribeLLMMetricData(describeLLMMetricDataRequest)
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
func TestClient_DescribeLLMServices(t *testing.T) {
	Tag := &Tag{
		Key:   util.PtrString(""),
		Value: util.PtrString(""),
	}
	describeLLMServicesRequest := &DescribeLLMServicesRequest{
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		ServiceName:   util.PtrString(""),
		ServiceId:     util.PtrString(""),
		Env:           util.PtrString(""),
		Tag:           Tag,
		OrderBy:       util.PtrString(""),
		Order:         util.PtrString(""),
	}
	result := &DescribeLLMServicesResponse{}
	result, err := APM_CLIENT.DescribeLLMServices(describeLLMServicesRequest)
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
func TestClient_DescribeLLMSession(t *testing.T) {
	describeLLMSessionRequest := &DescribeLLMSessionRequest{
		SessionID:     util.PtrString(""),
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
	}
	result := &DescribeLLMSessionResponse{}
	result, err := APM_CLIENT.DescribeLLMSession(describeLLMSessionRequest)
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
func TestClient_DescribeLLMSessionTraces(t *testing.T) {
	describeLLMSessionTracesRequest := &DescribeLLMSessionTracesRequest{
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		SessionID:     util.PtrString(""),
		Marker:        util.PtrString(""),
	}
	result := &DescribeLLMSessionTracesResponse{}
	result, err := APM_CLIENT.DescribeLLMSessionTraces(describeLLMSessionTracesRequest)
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
func TestClient_DescribeLLMSessions(t *testing.T) {
	describeLLMSessionsRequest := &DescribeLLMSessionsRequest{
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		Filters:       []*Filter{},
		OrderBy:       util.PtrString(""),
		Order:         util.PtrString(""),
		PageNo:        util.PtrInt32(int32(0)),
		PageSize:      util.PtrInt32(int32(0)),
	}
	result := &DescribeLLMSessionsResponse{}
	result, err := APM_CLIENT.DescribeLLMSessions(describeLLMSessionsRequest)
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
func TestClient_DescribeLLMSessionsStatistics(t *testing.T) {
	describeLLMSessionsStatisticsRequest := &DescribeLLMSessionsStatisticsRequest{
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		Filters:       []*Filter{},
	}
	result := &DescribeLLMSessionsStatisticsResponse{}
	result, err := APM_CLIENT.DescribeLLMSessionsStatistics(describeLLMSessionsStatisticsRequest)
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
func TestClient_DescribeLLMSpans(t *testing.T) {
	describeLLMSpansRequest := &DescribeLLMSpansRequest{
		BeginDatetime:       util.PtrString(""),
		EndDatetime:         util.PtrString(""),
		ParseLLMInputOutput: util.PtrBool(false),
		Filters:             []*Filter{},
		OrderBy:             util.PtrString(""),
		Order:               util.PtrString(""),
		Marker:              util.PtrString(""),
	}
	result := &DescribeLLMSpansResponse{}
	result, err := APM_CLIENT.DescribeLLMSpans(describeLLMSpansRequest)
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
func TestClient_DescribeLLMTrace(t *testing.T) {
	describeLLMTraceRequest := &DescribeLLMTraceRequest{
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		TraceId:       util.PtrString(""),
		Filters:       []*Filter{},
		ReturnHeight:  util.PtrBool(false),
	}
	result := &DescribeLLMTraceResponse{}
	result, err := APM_CLIENT.DescribeLLMTrace(describeLLMTraceRequest)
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
func TestClient_DescribeLLMTraces(t *testing.T) {
	describeLLMTracesRequest := &DescribeLLMTracesRequest{
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		Filters:       []*Filter{},
		OrderBy:       util.PtrString(""),
		Order:         util.PtrString(""),
		PageNo:        util.PtrInt32(int32(0)),
		PageSize:      util.PtrInt32(int32(0)),
	}
	result := &DescribeLLMTracesResponse{}
	result, err := APM_CLIENT.DescribeLLMTraces(describeLLMTracesRequest)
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
func TestClient_DescribeLLMTracesStatistics(t *testing.T) {
	describeLLMTracesStatisticsRequest := &DescribeLLMTracesStatisticsRequest{
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		Filters:       []*Filter{},
	}
	result := &DescribeLLMTracesStatisticsResponse{}
	result, err := APM_CLIENT.DescribeLLMTracesStatistics(describeLLMTracesStatisticsRequest)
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
func TestClient_DescribeLLMUsers(t *testing.T) {
	describeLLMUsersRequest := &DescribeLLMUsersRequest{
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		Filters:       []*Filter{},
		OrderBy:       util.PtrString(""),
		Order:         util.PtrString(""),
		PageNo:        util.PtrInt32(int32(0)),
		PageSize:      util.PtrInt32(int32(0)),
	}
	result := &DescribeLLMUsersResponse{}
	result, err := APM_CLIENT.DescribeLLMUsers(describeLLMUsersRequest)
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
func TestClient_DescribeMetricData(t *testing.T) {
	describeMetricDataRequest := &DescribeMetricDataRequest{
		Action:                 util.PtrString(""),
		Metrics:                []*MetricQuery{},
		MetricsName:            util.PtrString(""),
		MetricsCompareTo:       []*string{},
		MetricsFilters:         []*Filter{},
		BeginDatetime:          util.PtrString(""),
		EndDatetime:            util.PtrString(""),
		Filters:                []*Filter{},
		GroupBy:                []*string{},
		OrderBy:                util.PtrString(""),
		Order:                  util.PtrString(""),
		Limit:                  util.PtrInt32(int32(0)),
		PeriodSeconds:          util.PtrInt32(int32(0)),
		ReserveEmptyDimensions: util.PtrBool(false),
	}
	result := &DescribeMetricDataResponse{}
	result, err := APM_CLIENT.DescribeMetricData(describeMetricDataRequest)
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
func TestClient_DescribePipeline(t *testing.T) {
	describePipelineRequest := &DescribePipelineRequest{
		Id: util.PtrString(""),
	}
	result := &DescribePipelineResponse{}
	result, err := APM_CLIENT.DescribePipeline(describePipelineRequest)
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
func TestClient_DescribePipelineStat(t *testing.T) {
	describePipelineStatRequest := &DescribePipelineStatRequest{
		Id: util.PtrString(""),
	}
	result := &DescribePipelineStatResponse{}
	result, err := APM_CLIENT.DescribePipelineStat(describePipelineStatRequest)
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
func TestClient_DescribePipelines(t *testing.T) {
	describePipelinesRequest := &DescribePipelinesRequest{
		Name:        util.PtrString(""),
		DatasetName: util.PtrString(""),
		Mode:        util.PtrString(""),
		State:       util.PtrString(""),
		OrderBy:     util.PtrString(""),
		Order:       util.PtrString(""),
		PageNo:      util.PtrInt32(int32(0)),
		PageSize:    util.PtrInt32(int32(0)),
	}
	result := &DescribePipelinesResponse{}
	result, err := APM_CLIENT.DescribePipelines(describePipelinesRequest)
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
func TestClient_DescribeRetentionLimit(t *testing.T) {
	result := &DescribeRetentionLimitResponse{}
	result, err := APM_CLIENT.DescribeRetentionLimit()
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
func TestClient_DescribeScoreConfig(t *testing.T) {
	describeScoreConfigRequest := &DescribeScoreConfigRequest{
		ScoreConfigId: util.PtrString(""),
	}
	result := &DescribeScoreConfigResponse{}
	result, err := APM_CLIENT.DescribeScoreConfig(describeScoreConfigRequest)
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
func TestClient_DescribeScoreConfigs(t *testing.T) {
	describeScoreConfigsRequest := &DescribeScoreConfigsRequest{
		Source:   util.PtrString(""),
		State:    util.PtrString(""),
		DataType: util.PtrString(""),
		Name:     util.PtrString(""),
		Keyword:  util.PtrString(""),
		OrderBy:  util.PtrString(""),
		Order:    util.PtrString(""),
		PageNo:   util.PtrInt32(int32(0)),
		PageSize: util.PtrInt32(int32(0)),
	}
	result := &DescribeScoreConfigsResponse{}
	result, err := APM_CLIENT.DescribeScoreConfigs(describeScoreConfigsRequest)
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
func TestClient_DescribeServiceConfig(t *testing.T) {
	describeServiceConfigRequest := &DescribeServiceConfigRequest{
		ServiceName: util.PtrString(""),
	}
	result := &DescribeServiceConfigResponse{}
	result, err := APM_CLIENT.DescribeServiceConfig(describeServiceConfigRequest)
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
func TestClient_DescribeServicesMetrics(t *testing.T) {
	describeServicesMetricsRequest := &DescribeServicesMetricsRequest{
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		Services:      []*string{},
		Metrics:       []*string{},
		MetricFilters: []*MetricFilter{},
	}
	result := &DescribeServicesMetricsResponse{}
	result, err := APM_CLIENT.DescribeServicesMetrics(describeServicesMetricsRequest)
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
func TestClient_DescribeServicesNames(t *testing.T) {
	Tag := &Tag{
		Key:   util.PtrString(""),
		Value: util.PtrString(""),
	}
	describeServicesNamesRequest := &DescribeServicesNamesRequest{
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		ServiceName:   util.PtrString(""),
		ServiceId:     util.PtrString(""),
		Language:      util.PtrString(""),
		Env:           util.PtrString(""),
		Source:        util.PtrString(""),
		Tag:           Tag,
		OrderBy:       util.PtrString(""),
		Order:         util.PtrString(""),
		MetricFilters: []*MetricFilter{},
	}
	result := &DescribeServicesNamesResponse{}
	result, err := APM_CLIENT.DescribeServicesNames(describeServicesNamesRequest)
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
func TestClient_DescribeSkill(t *testing.T) {
	describeSkillRequest := &DescribeSkillRequest{
		Id: util.PtrString(""),
	}
	result := &DescribeSkillResponse{}
	result, err := APM_CLIENT.DescribeSkill(describeSkillRequest)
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
func TestClient_DescribeSkills(t *testing.T) {
	describeSkillsRequest := &DescribeSkillsRequest{
		Name:     util.PtrString(""),
		Ids:      []*string{},
		Source:   util.PtrString(""),
		OrderBy:  util.PtrString(""),
		Order:    util.PtrString(""),
		PageNo:   util.PtrInt32(int32(0)),
		PageSize: util.PtrInt32(int32(0)),
	}
	result := &DescribeSkillsResponse{}
	result, err := APM_CLIENT.DescribeSkills(describeSkillsRequest)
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
func TestClient_DescribeSpanFieldValues(t *testing.T) {
	describeSpanFieldValuesRequest := &DescribeSpanFieldValuesRequest{
		Action:        util.PtrString(""),
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		Key:           util.PtrString(""),
		Filters:       []*Filter{},
	}
	result := &DescribeSpanFieldValuesResponse{}
	result, err := APM_CLIENT.DescribeSpanFieldValues(describeSpanFieldValuesRequest)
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
func TestClient_DescribeSpans(t *testing.T) {
	describeSpansRequest := &DescribeSpansRequest{
		Action:        util.PtrString(""),
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		Filters:       []*Filter{},
		OrderBy:       util.PtrString(""),
		Order:         util.PtrString(""),
		Marker:        util.PtrString(""),
	}
	result := &DescribeSpansResponse{}
	result, err := APM_CLIENT.DescribeSpans(describeSpansRequest)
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
func TestClient_DescribeTopology(t *testing.T) {
	describeTopologyRequest := &DescribeTopologyRequest{
		Action:        util.PtrString(""),
		ServiceName:   util.PtrString(""),
		Env:           util.PtrString(""),
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
	}
	result := &DescribeTopologyResponse{}
	result, err := APM_CLIENT.DescribeTopology(describeTopologyRequest)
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
func TestClient_DescribeTrace(t *testing.T) {
	describeTraceRequest := &DescribeTraceRequest{
		Action:        util.PtrString(""),
		SpanDatetime:  util.PtrString(""),
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		TraceId:       util.PtrString(""),
		Filters:       []*Filter{},
		ReturnHeight:  util.PtrBool(false),
	}
	result := &DescribeTraceResponse{}
	result, err := APM_CLIENT.DescribeTrace(describeTraceRequest)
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
func TestClient_DescribeTraceMetricData(t *testing.T) {
	describeTraceMetricDataRequest := &DescribeTraceMetricDataRequest{
		Action:        util.PtrString(""),
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		Metrics:       []*TraceMetricQuery{},
		MetricsName:   util.PtrString(""),
		Filters:       []*Filter{},
		GroupBy:       []*string{},
		PeriodSeconds: util.PtrInt32(int32(0)),
		Aggregate:     []*string{},
	}
	result := &DescribeTraceMetricDataResponse{}
	result, err := APM_CLIENT.DescribeTraceMetricData(describeTraceMetricDataRequest)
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
func TestClient_DescribeTrajectories(t *testing.T) {
	describeTrajectoriesRequest := &DescribeTrajectoriesRequest{
		BeginTime: util.PtrString(""),
		EndTime:   util.PtrString(""),
		Filters:   []*Filter{},
		OrderBy:   util.PtrString(""),
		Order:     util.PtrString(""),
		Marker:    util.PtrString(""),
	}
	result := &DescribeTrajectoriesResponse{}
	result, err := APM_CLIENT.DescribeTrajectories(describeTrajectoriesRequest)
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
func TestClient_DescribeTrajectory(t *testing.T) {
	describeTrajectoryRequest := &DescribeTrajectoryRequest{
		StartTime: util.PtrString(""),
		TraceId:   util.PtrString(""),
	}
	result := &DescribeTrajectoryResponse{}
	result, err := APM_CLIENT.DescribeTrajectory(describeTrajectoryRequest)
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
func TestClient_DescribeTrajectoryPipeline(t *testing.T) {
	result := &DescribeTrajectoryPipelineResponse{}
	result, err := APM_CLIENT.DescribeTrajectoryPipeline()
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
func TestClient_ExportAnnotationQueueItems(t *testing.T) {
	exportAnnotationQueueItemsRequest := &ExportAnnotationQueueItemsRequest{
		QueueId:      util.PtrString(""),
		TraceIds:     []*string{},
		ExportFormat: util.PtrString(""),
	}
	result := &ExportAnnotationQueueItemsResponse{}
	result, err := APM_CLIENT.ExportAnnotationQueueItems(exportAnnotationQueueItemsRequest)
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
func TestClient_ExportCompareExperimentResults(t *testing.T) {
	exportCompareExperimentResultsRequest := &ExportCompareExperimentResultsRequest{
		BaseExperimentRunId:    util.PtrString(""),
		CompareExprimentRunIds: []*string{},
		DatasetRecordId:        util.PtrString(""),
		State:                  util.PtrString(""),
		EvaluationState:        util.PtrString(""),
		EvaluationResults:      []*ExperimentScoreRange{},
		EvaluationResultsDelta: []*ExperimentScoreDelta{},
		DatasetRecords:         []*Filter{},
		ExportFormat:           util.PtrString(""),
		ExportContents:         []*string{},
	}
	result := &ExportCompareExperimentResultsResponse{}
	result, err := APM_CLIENT.ExportCompareExperimentResults(exportCompareExperimentResultsRequest)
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
func TestClient_ExportDatasetRecords(t *testing.T) {
	exportDatasetRecordsRequest := &ExportDatasetRecordsRequest{
		Id:           util.PtrString(""),
		Query:        util.PtrString(""),
		ExportFormat: util.PtrString(""),
		ExportCount:  util.PtrInt32(int32(0)),
	}
	result := &ExportDatasetRecordsResponse{}
	result, err := APM_CLIENT.ExportDatasetRecords(exportDatasetRecordsRequest)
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
func TestClient_ExportExperimentResults(t *testing.T) {
	exportExperimentResultsRequest := &ExportExperimentResultsRequest{
		ExperimentRunId:   util.PtrString(""),
		DatasetRecordId:   util.PtrString(""),
		State:             util.PtrString(""),
		EvaluationState:   util.PtrString(""),
		EvaluationResults: []*ExperimentScoreRange{},
		DatasetRecords:    []*Filter{},
		ExportFormat:      util.PtrString(""),
		ExportContents:    []*string{},
	}
	result := &ExportExperimentResultsResponse{}
	result, err := APM_CLIENT.ExportExperimentResults(exportExperimentResultsRequest)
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
func TestClient_ExportTrajectories(t *testing.T) {
	exportTrajectoriesRequest := &ExportTrajectoriesRequest{
		BeginTime:    util.PtrString(""),
		EndTime:      util.PtrString(""),
		Filters:      []*Filter{},
		OrderBy:      util.PtrString(""),
		Order:        util.PtrString(""),
		ExportFormat: util.PtrString(""),
		ExportCount:  util.PtrInt32(int32(0)),
	}
	result := &ExportTrajectoriesResponse{}
	result, err := APM_CLIENT.ExportTrajectories(exportTrajectoriesRequest)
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
func TestClient_PreviewDatasetRecords(t *testing.T) {
	ColumnMapping := &Mapping{
		Input:          []*string{},
		ExpectedOutput: []*string{},
		Metadata:       []*string{},
	}
	previewDatasetRecordsRequest := &PreviewDatasetRecordsRequest{
		ServiceNames:        []*string{},
		Query:               util.PtrString(""),
		Granule:             util.PtrString(""),
		BeginTimestamp:      util.PtrString(""),
		EndTimestamp:        util.PtrString(""),
		ColumnMapping:       ColumnMapping,
		Limit:               util.PtrInt32(int32(0)),
		TraceId:             util.PtrString(""),
		TraceStartTimestamp: util.PtrString(""),
	}
	result := &PreviewDatasetRecordsResponse{}
	result, err := APM_CLIENT.PreviewDatasetRecords(previewDatasetRecordsRequest)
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
func TestClient_SaveAnnotation(t *testing.T) {
	saveAnnotationRequest := &SaveAnnotationRequest{
		TraceId:   util.PtrString(""),
		StartTime: util.PtrString(""),
		EndTime:   util.PtrString(""),
		QueueId:   util.PtrString(""),
		Scores:    []*AnnotationAnswer{},
	}
	result := &SaveAnnotationResponse{}
	result, err := APM_CLIENT.SaveAnnotation(saveAnnotationRequest)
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
func TestClient_UpdateAgentApi(t *testing.T) {
	PrivateNetwork := &AgentApiPrivateNetwork{
		Region: util.PtrString(""),
		VpcId:  util.PtrString(""),
	}
	updateAgentApiRequest := &UpdateAgentApiRequest{
		Id:                   util.PtrString(""),
		Name:                 util.PtrString(""),
		Description:          util.PtrString(""),
		Endpoint:             util.PtrString(""),
		NetworkType:          util.PtrString(""),
		PrivateNetwork:       PrivateNetwork,
		Headers:              []*AgentApiHeader{},
		MaxRequestsPerSecond: util.PtrInt64(int64(0)),
		TimeoutMilliSeconds:  util.PtrInt64(int64(0)),
		MaxRetries:           util.PtrInt64(int64(0)),
	}
	result := &UpdateAgentApiResponse{}
	result, err := APM_CLIENT.UpdateAgentApi(updateAgentApiRequest)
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
func TestClient_UpdateAnnotationQueue(t *testing.T) {
	updateAnnotationQueueRequest := &UpdateAnnotationQueueRequest{
		QueueId:                      util.PtrString(""),
		Name:                         util.PtrString(""),
		Description:                  util.PtrString(""),
		ScoreConfigIds:               []*string{},
		RequiredScoreConfigIds:       []*string{},
		ReasonEnabledScoreConfigIds:  []*string{},
		ReasonRequiredScoreConfigIds: []*string{},
	}
	result := &UpdateAnnotationQueueResponse{}
	result, err := APM_CLIENT.UpdateAnnotationQueue(updateAnnotationQueueRequest)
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
func TestClient_UpdateDataset(t *testing.T) {
	updateDatasetRequest := &UpdateDatasetRequest{
		Id:          util.PtrString(""),
		Name:        util.PtrString(""),
		Description: util.PtrString(""),
	}
	result := &UpdateDatasetResponse{}
	result, err := APM_CLIENT.UpdateDataset(updateDatasetRequest)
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
func TestClient_UpdateDatasetRecords(t *testing.T) {
	updateDatasetRecordsRequest := &UpdateDatasetRecordsRequest{
		Id:      util.PtrString(""),
		Records: []*DatasetRecord{},
	}
	result := &UpdateDatasetRecordsResponse{}
	result, err := APM_CLIENT.UpdateDatasetRecords(updateDatasetRecordsRequest)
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
func TestClient_UpdateEvaluationLLMApi(t *testing.T) {
	updateEvaluationLLMApiRequest := &UpdateEvaluationLLMApiRequest{
		Id:                      util.PtrString(""),
		Name:                    util.PtrString(""),
		Description:             util.PtrString(""),
		Protocol:                util.PtrString(""),
		Endpoint:                util.PtrString(""),
		ApiKey:                  util.PtrString(""),
		ModelName:               util.PtrString(""),
		TimeoutSeconds:          util.PtrFloat64(float64(0)),
		MaxPromptTokenCount:     util.PtrInt32(int32(0)),
		MaxCompletionTokenCount: util.PtrInt32(int32(0)),
	}
	result := &UpdateEvaluationLLMApiResponse{}
	result, err := APM_CLIENT.UpdateEvaluationLLMApi(updateEvaluationLLMApiRequest)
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
func TestClient_UpdateEvaluationRunStatus(t *testing.T) {
	updateEvaluationRunStatusRequest := &UpdateEvaluationRunStatusRequest{
		Id:    util.PtrString(""),
		State: util.PtrString(""),
	}
	result := &UpdateEvaluationRunStatusResponse{}
	result, err := APM_CLIENT.UpdateEvaluationRunStatus(updateEvaluationRunStatusRequest)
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
func TestClient_UpdateEvaluationStrategy(t *testing.T) {
	Datasource := &Datasource{
		Services: []*string{},
		Filter:   util.PtrString(""),
	}
	updateEvaluationStrategyRequest := &UpdateEvaluationStrategyRequest{
		Id:         util.PtrString(""),
		Datasource: Datasource,
	}
	result := &UpdateEvaluationStrategyResponse{}
	result, err := APM_CLIENT.UpdateEvaluationStrategy(updateEvaluationStrategyRequest)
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
func TestClient_UpdateEvaluator(t *testing.T) {
	Judgement := &EvalJudgementRequest{
		Prompt:   util.PtrString(""),
		SkillIds: []*string{},
		Code: &EvalCode{
			Language:       util.PtrString(""),
			Source:         util.PtrString(""),
			TimeoutSeconds: util.PtrInt32(int32(0)),
		},
		Score: &EvalScoreField{
			DataType:    util.PtrString(""),
			Min:         util.PtrFloat64(float64(0)),
			Max:         util.PtrFloat64(float64(0)),
			EnumValues:  []*string{},
			MultiSelect: util.PtrBool(false),
			Rule:        util.PtrString(""),
		},
	}
	updateEvaluatorRequest := &UpdateEvaluatorRequest{
		Id:          util.PtrString(""),
		Name:        util.PtrString(""),
		Description: util.PtrString(""),
		Tags:        []*string{},
		Method:      util.PtrString(""),
		Granules:    []*string{},
		Judgement:   Judgement,
	}
	result := &UpdateEvaluatorResponse{}
	result, err := APM_CLIENT.UpdateEvaluator(updateEvaluatorRequest)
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
func TestClient_UpdateExperimentRun(t *testing.T) {
	Statistics := &ExperimentRunStatisticsRequest{
		SuccessResultCount: util.PtrInt64(int64(0)),
		FailedResultCount:  util.PtrInt64(int64(0)),
		InputTokenCount:    util.PtrInt64(int64(0)),
		OutputTokenCount:   util.PtrInt64(int64(0)),
	}
	updateExperimentRunRequest := &UpdateExperimentRunRequest{
		Id:         util.PtrString(""),
		State:      util.PtrString(""),
		Reason:     util.PtrString(""),
		Statistics: Statistics,
	}
	result := &UpdateExperimentRunResponse{}
	result, err := APM_CLIENT.UpdateExperimentRun(updateExperimentRunRequest)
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
func TestClient_UpdateExperimentRunStatisticsDelta(t *testing.T) {
	updateExperimentRunStatisticsDeltaRequest := &UpdateExperimentRunStatisticsDeltaRequest{
		Id:                 util.PtrString(""),
		SuccessResultCount: util.PtrInt64(int64(0)),
		FailedResultCount:  util.PtrInt64(int64(0)),
		InputTokenCount:    util.PtrInt64(int64(0)),
		OutputTokenCount:   util.PtrInt64(int64(0)),
	}
	result := &UpdateExperimentRunStatisticsDeltaResponse{}
	result, err := APM_CLIENT.UpdateExperimentRunStatisticsDelta(updateExperimentRunStatisticsDeltaRequest)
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
func TestClient_UpdateExperimentStrategy(t *testing.T) {
	Evaluation := &ExperimentStrategyEvaluationRequest{
		Evaluators: []*EvaluatorReference{},
		LlmApiId:   util.PtrString(""),
	}
	updateExperimentStrategyRequest := &UpdateExperimentStrategyRequest{
		Id:          util.PtrString(""),
		Name:        util.PtrString(""),
		Description: util.PtrString(""),
		DatasetId:   util.PtrString(""),
		Evaluation:  Evaluation,
	}
	result := &UpdateExperimentStrategyResponse{}
	result, err := APM_CLIENT.UpdateExperimentStrategy(updateExperimentStrategyRequest)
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
func TestClient_UpdatePipelineState(t *testing.T) {
	updatePipelineStateRequest := &UpdatePipelineStateRequest{
		Id:    util.PtrString(""),
		State: util.PtrString(""),
	}
	result := &UpdatePipelineStateResponse{}
	result, err := APM_CLIENT.UpdatePipelineState(updatePipelineStateRequest)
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
func TestClient_UpdateScoreConfig(t *testing.T) {
	updateScoreConfigRequest := &UpdateScoreConfigRequest{
		ScoreConfigId: util.PtrString(""),
		State:         util.PtrString(""),
		Name:          util.PtrString(""),
		Description:   util.PtrString(""),
		Rule:          util.PtrString(""),
		EnumValues:    []*string{},
		MultiSelect:   util.PtrBool(false),
		Min:           util.PtrFloat64(float64(0)),
		Max:           util.PtrFloat64(float64(0)),
	}
	result := &UpdateScoreConfigResponse{}
	result, err := APM_CLIENT.UpdateScoreConfig(updateScoreConfigRequest)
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
func TestClient_UpdateServiceConfig(t *testing.T) {
	SampleConfig := &SampleConfig{
		Enabled:    util.PtrBool(false),
		Processors: []*SampleProcessor{},
	}
	LoggingConfig := &LoggingConfig{
		Enabled:      util.PtrBool(false),
		Region:       util.PtrString(""),
		Project:      util.PtrString(""),
		LogStoreName: util.PtrString(""),
		TraceIdIndex: util.PtrString(""),
		TraceIdKey:   util.PtrString(""),
		SpanIdIndex:  util.PtrString(""),
		SpanIdKey:    util.PtrString(""),
	}
	RequestConfig := &ServiceRequestConfig{
		Global:                            util.PtrBool(false),
		ServerSlowRequestThresholdSeconds: util.PtrFloat64(float64(0)),
		DbSlowRequestThresholdSeconds:     util.PtrFloat64(float64(0)),
		OkHttpStatus:                      []*int32{},
	}
	TopoConfig := &ServiceTopoConfig{
		Global:                  util.PtrBool(false),
		RequestSecondsThreshold: util.PtrFloat64(float64(0)),
		ErrorRateThreshold:      util.PtrFloat64(float64(0)),
	}
	MllmResourceDumpConfig := &MllmResourceDumpConfig{
		RetentionDays: util.PtrInt32(int32(0)),
		Bucket:        util.PtrString(""),
	}
	updateServiceConfigRequest := &UpdateServiceConfigRequest{
		ServiceNames:           []*string{},
		SampleConfig:           SampleConfig,
		LoggingConfig:          LoggingConfig,
		RequestConfig:          RequestConfig,
		TopoConfig:             TopoConfig,
		MllmResourceDumpConfig: MllmResourceDumpConfig,
	}
	result := &UpdateServiceConfigResponse{}
	result, err := APM_CLIENT.UpdateServiceConfig(updateServiceConfigRequest)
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
func TestClient_UpdateSkill(t *testing.T) {
	updateSkillRequest := &UpdateSkillRequest{
		Id:          util.PtrString(""),
		Description: util.PtrString(""),
		File:        nil,
	}
	result := &UpdateSkillResponse{}
	result, err := APM_CLIENT.UpdateSkill(updateSkillRequest)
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
func TestClient_UpdateTrajectoryPipelineState(t *testing.T) {
	updateTrajectoryPipelineStateRequest := &UpdateTrajectoryPipelineStateRequest{
		State: util.PtrString(""),
	}
	result := &UpdateTrajectoryPipelineStateResponse{}
	result, err := APM_CLIENT.UpdateTrajectoryPipelineState(updateTrajectoryPipelineStateRequest)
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
func TestClient_ValidateEvaluationLLMApi(t *testing.T) {
	validateEvaluationLLMApiRequest := &ValidateEvaluationLLMApiRequest{
		Protocol:       util.PtrString(""),
		Endpoint:       util.PtrString(""),
		ApiKey:         util.PtrString(""),
		ModelName:      util.PtrString(""),
		TimeoutSeconds: util.PtrFloat64(float64(0)),
	}
	result := &ValidateEvaluationLLMApiResponse{}
	result, err := APM_CLIENT.ValidateEvaluationLLMApi(validateEvaluationLLMApiRequest)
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
