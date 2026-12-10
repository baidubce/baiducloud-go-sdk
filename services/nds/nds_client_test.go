package nds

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
	NDS_CLIENT *Client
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
	NDS_CLIENT, _ = NewClient(confObj.AK, confObj.SK, confObj.Endpoint)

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

func TestClient_CreateAnalysisPath(t *testing.T) {
	createAnalysisPathRequest := &CreateAnalysisPathRequest{
		ClientToken:  util.PtrString(""),
		Name:         util.PtrString(""),
		Description:  util.PtrString(""),
		SourceType:   util.PtrString(""),
		SourceRegion: util.PtrString(""),
		SourceVpcId:  util.PtrString(""),
		SourceIp:     util.PtrString(""),
		SourcePort:   util.PtrInt32(int32(0)),
		SourceId:     util.PtrString(""),
		DestType:     util.PtrString(""),
		DestRegion:   util.PtrString(""),
		DestVpcId:    util.PtrString(""),
		DestIp:       util.PtrString(""),
		DestPort:     util.PtrInt32(int32(0)),
		DestId:       util.PtrString(""),
		Protocol:     util.PtrString(""),
	}
	result := &CreateAnalysisPathResponse{}
	result, err := NDS_CLIENT.CreateAnalysisPath(createAnalysisPathRequest)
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
func TestClient_CreateDiagnose(t *testing.T) {
	createDiagnoseRequest := &CreateDiagnoseRequest{
		ClientToken:        util.PtrString(""),
		ResourceInstanceId: util.PtrString(""),
		ResourceType:       util.PtrString(""),
		ResourceRegion:     util.PtrString(""),
		Description:        util.PtrString(""),
	}
	result := &CreateDiagnoseResponse{}
	result, err := NDS_CLIENT.CreateDiagnose(createDiagnoseRequest)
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
func TestClient_DeleteAnalysisPath(t *testing.T) {
	deleteAnalysisPathRequest := &DeleteAnalysisPathRequest{
		PathId:      util.PtrString(""),
		ClientToken: util.PtrString(""),
	}
	err := NDS_CLIENT.DeleteAnalysisPath(deleteAnalysisPathRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteAnalysisReport(t *testing.T) {
	deleteAnalysisReportRequest := &DeleteAnalysisReportRequest{
		ReportId:    util.PtrString(""),
		ClientToken: util.PtrString(""),
	}
	err := NDS_CLIENT.DeleteAnalysisReport(deleteAnalysisReportRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetAnalysisReport(t *testing.T) {
	getAnalysisReportRequest := &GetAnalysisReportRequest{
		ReportId: util.PtrString(""),
	}
	result := &GetAnalysisReportResponse{}
	result, err := NDS_CLIENT.GetAnalysisReport(getAnalysisReportRequest)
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
func TestClient_GetDiagnosisDetail(t *testing.T) {
	getDiagnosisDetailRequest := &GetDiagnosisDetailRequest{
		DiagnosisInstanceId: util.PtrString(""),
	}
	result := &GetDiagnosisDetailResponse{}
	result, err := NDS_CLIENT.GetDiagnosisDetail(getDiagnosisDetailRequest)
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
func TestClient_ListDiagnosis(t *testing.T) {
	listDiagnosisRequest := &ListDiagnosisRequest{
		Marker:                  util.PtrString(""),
		MaxKeys:                 util.PtrInt32(int32(0)),
		ResourceType:            util.PtrString(""),
		DiagnosisInstanceStatus: util.PtrString(""),
	}
	result := &ListDiagnosisResponse{}
	result, err := NDS_CLIENT.ListDiagnosis(listDiagnosisRequest)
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
func TestClient_ListHistoryDiagnosis(t *testing.T) {
	listHistoryDiagnosisRequest := &ListHistoryDiagnosisRequest{
		ResourceInstanceId: util.PtrString(""),
		Marker:             util.PtrString(""),
		MaxKeys:            util.PtrInt32(int32(0)),
	}
	result := &ListHistoryDiagnosisResponse{}
	result, err := NDS_CLIENT.ListHistoryDiagnosis(listHistoryDiagnosisRequest)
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
func TestClient_StartAnalysis(t *testing.T) {
	startAnalysisRequest := &StartAnalysisRequest{
		PathId:      util.PtrString(""),
		ClientToken: util.PtrString(""),
	}
	result := &StartAnalysisResponse{}
	result, err := NDS_CLIENT.StartAnalysis(startAnalysisRequest)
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
