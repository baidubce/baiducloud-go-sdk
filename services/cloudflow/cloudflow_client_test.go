package cloudflow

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
	CLOUDFLOW_CLIENT *Client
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
	CLOUDFLOW_CLIENT, _ = NewClient(confObj.AK, confObj.SK, confObj.Endpoint)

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

func TestClient_CreateMigrationFromList(t *testing.T) {
	SourceConfig := &ListSourceConfig{
		Provider:           util.PtrString(""),
		Ak:                 util.PtrString(""),
		Sk:                 util.PtrString(""),
		SessionToken:       util.PtrString(""),
		Endpoint:           util.PtrString(""),
		Region:             util.PtrString(""),
		Bucket:             util.PtrString(""),
		ListFileURL:        []*string{},
		ObjectListLocation: util.PtrString(""),
		ManifestURL:        util.PtrString(""),
		KeepPath:           util.PtrInt32(int32(0)),
	}
	DestinationConfig := &DestinationConfig{
		Ak:           util.PtrString(""),
		Sk:           util.PtrString(""),
		SessionToken: util.PtrString(""),
		Bucket:       util.PtrString(""),
		Prefix:       util.PtrString(""),
		Region:       util.PtrString(""),
		Acl:          util.PtrString(""),
		StorageClass: util.PtrString(""),
		Endpoint:     util.PtrString(""),
		Provider:     util.PtrString(""),
		RenameMode:   util.PtrString(""),
		AppID:        util.PtrString(""),
		SpaceToken:   util.PtrString(""),
	}
	MigrationType := &MigrationType{
		CloudflowType:               util.PtrString(""),
		IncreaseScanIntervalInHours: util.PtrInt32(int32(0)),
		IncreaseTimes:               util.PtrInt32(int32(0)),
	}
	DailySchedule := &DailySchedule{
		Start: util.PtrString(""),
		End:   util.PtrString(""),
	}
	ValidationMethodConfig := &ValidationMethodConfig{
		EnableCRC64ECMAValidation: util.PtrBool(false),
		EnableMD5Validation:       util.PtrBool(false),
	}
	createMigrationFromListRequest := &CreateMigrationFromListRequest{
		Name:                   util.PtrString(""),
		ScheduleStartTime:      util.PtrInt32(int32(0)),
		Strategy:               util.PtrString(""),
		SourceConfig:           SourceConfig,
		DestinationConfig:      DestinationConfig,
		Qps:                    util.PtrInt32(int32(0)),
		PerformanceSetting:     []*PerformanceSetting{},
		MigrationType:          MigrationType,
		MigrationMode:          util.PtrString(""),
		DailySchedule:          DailySchedule,
		ValidationMethodConfig: ValidationMethodConfig,
		ReportLocation:         util.PtrString(""),
		AgentName:              util.PtrString(""),
	}
	result := &CreateMigrationFromListResponse{}
	result, err := CLOUDFLOW_CLIENT.CreateMigrationFromList(createMigrationFromListRequest)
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
func TestClient_CreateMigrationTask(t *testing.T) {
	SourceConfig := &SourceConfig{
		Provider:        util.PtrString(""),
		Ak:              util.PtrString(""),
		Sk:              util.PtrString(""),
		SessionToken:    util.PtrString(""),
		Endpoint:        util.PtrString(""),
		Region:          util.PtrString(""),
		Bucket:          util.PtrString(""),
		Prefixes:        []*string{},
		ObjectBeginTime: util.PtrInt32(int32(0)),
		ObjectEndTime:   util.PtrInt32(int32(0)),
		UrlList:         util.PtrString(""),
		KeepPath:        util.PtrInt32(int32(0)),
		ShareCode:       util.PtrString(""),
		ShareLink:       util.PtrString(""),
		AppID:           util.PtrString(""),
		SpaceToken:      util.PtrString(""),
	}
	DestinationConfig := &DestinationConfig{
		Ak:           util.PtrString(""),
		Sk:           util.PtrString(""),
		SessionToken: util.PtrString(""),
		Bucket:       util.PtrString(""),
		Prefix:       util.PtrString(""),
		Region:       util.PtrString(""),
		Acl:          util.PtrString(""),
		StorageClass: util.PtrString(""),
		Endpoint:     util.PtrString(""),
		Provider:     util.PtrString(""),
		RenameMode:   util.PtrString(""),
		AppID:        util.PtrString(""),
		SpaceToken:   util.PtrString(""),
	}
	MigrationType := &MigrationType{
		CloudflowType:               util.PtrString(""),
		IncreaseScanIntervalInHours: util.PtrInt32(int32(0)),
		IncreaseTimes:               util.PtrInt32(int32(0)),
	}
	DailySchedule := &DailySchedule{
		Start: util.PtrString(""),
		End:   util.PtrString(""),
	}
	ValidationMethodConfig := &ValidationMethodConfig{
		EnableCRC64ECMAValidation: util.PtrBool(false),
		EnableMD5Validation:       util.PtrBool(false),
	}
	createMigrationTaskRequest := &CreateMigrationTaskRequest{
		Name:                   util.PtrString(""),
		ScheduleStartTime:      util.PtrInt32(int32(0)),
		Strategy:               util.PtrString(""),
		SourceConfig:           SourceConfig,
		DestinationConfig:      DestinationConfig,
		Qps:                    util.PtrInt32(int32(0)),
		PerformanceSetting:     []*PerformanceSetting{},
		NotIncludeContent:      []*string{},
		MigrationType:          MigrationType,
		MigrationMode:          util.PtrString(""),
		DailySchedule:          DailySchedule,
		ValidationMethodConfig: ValidationMethodConfig,
		AgentName:              util.PtrString(""),
	}
	result := &CreateMigrationTaskResponse{}
	result, err := CLOUDFLOW_CLIENT.CreateMigrationTask(createMigrationTaskRequest)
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
func TestClient_DeleteMigrationTask(t *testing.T) {
	deleteMigrationTaskRequest := &DeleteMigrationTaskRequest{
		TaskID: util.PtrString(""),
	}
	result := &DeleteMigrationTaskResponse{}
	result, err := CLOUDFLOW_CLIENT.DeleteMigrationTask(deleteMigrationTaskRequest)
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
func TestClient_GetMigrationResult(t *testing.T) {
	getMigrationResultRequest := &GetMigrationResultRequest{
		TaskID: util.PtrString(""),
	}
	result := &GetMigrationResultResponse{}
	result, err := CLOUDFLOW_CLIENT.GetMigrationResult(getMigrationResultRequest)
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
func TestClient_GetMigrationTask(t *testing.T) {
	getMigrationTaskRequest := &GetMigrationTaskRequest{
		TaskID: util.PtrString(""),
	}
	result := &GetMigrationTaskResponse{}
	result, err := CLOUDFLOW_CLIENT.GetMigrationTask(getMigrationTaskRequest)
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
func TestClient_ListAgents(t *testing.T) {
	result := &ListAgentsResponse{}
	result, err := CLOUDFLOW_CLIENT.ListAgents()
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
func TestClient_ListMigrationTasksSimple(t *testing.T) {
	result := &ListMigrationTasksSimpleResponse{}
	result, err := CLOUDFLOW_CLIENT.ListMigrationTasksSimple()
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
func TestClient_PauseMigrationTask(t *testing.T) {
	pauseMigrationTaskRequest := &PauseMigrationTaskRequest{
		TaskID: util.PtrString(""),
	}
	result := &PauseMigrationTaskResponse{}
	result, err := CLOUDFLOW_CLIENT.PauseMigrationTask(pauseMigrationTaskRequest)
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
func TestClient_ResumeMigrationTask(t *testing.T) {
	resumeMigrationTaskRequest := &ResumeMigrationTaskRequest{
		TaskID: util.PtrString(""),
	}
	result := &ResumeMigrationTaskResponse{}
	result, err := CLOUDFLOW_CLIENT.ResumeMigrationTask(resumeMigrationTaskRequest)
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
func TestClient_RetryMigrationTask(t *testing.T) {
	retryMigrationTaskRequest := &RetryMigrationTaskRequest{
		TaskID: util.PtrString(""),
	}
	result := &RetryMigrationTaskResponse{}
	result, err := CLOUDFLOW_CLIENT.RetryMigrationTask(retryMigrationTaskRequest)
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
