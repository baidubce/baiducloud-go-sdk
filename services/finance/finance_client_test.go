package finance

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
	FINANCE_CLIENT *Client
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
	FINANCE_CLIENT, _ = NewClient(confObj.AK, confObj.SK, confObj.Endpoint)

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

func TestClient_CreateRenewResourceRule(t *testing.T) {
	createRenewResourceRuleRequest := &CreateRenewResourceRuleRequest{
		AccountId:     util.PtrString(""),
		ServiceType:   util.PtrString(""),
		Region:        util.PtrString(""),
		InstanceId:    util.PtrString(""),
		RenewTimeUnit: util.PtrString(""),
		RenewTime:     util.PtrString(""),
	}
	err := FINANCE_CLIENT.CreateRenewResourceRule(createRenewResourceRuleRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetRenewResourceList(t *testing.T) {
	getRenewResourceListRequest := &GetRenewResourceListRequest{
		QueryAccountId:     util.PtrString(""),
		ServiceType:        util.PtrString(""),
		Region:             util.PtrString(""),
		ExpiredDays:        util.PtrInt32(int32(0)),
		ShortOrInstanceIds: []*string{},
		PageNo:             util.PtrInt32(int32(0)),
		PageSize:           util.PtrInt32(int32(0)),
	}
	result := &GetRenewResourceListResponse{}
	result, err := FINANCE_CLIENT.GetRenewResourceList(getRenewResourceListRequest)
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
func TestClient_QueryChargeItemBill(t *testing.T) {
	queryChargeItemBillRequest := &QueryChargeItemBillRequest{
		BillMonth:      util.PtrString(""),
		BeginTime:      util.PtrString(""),
		EndTime:        util.PtrString(""),
		ServiceType:    util.PtrString(""),
		QueryAccountId: util.PtrString(""),
		PageNo:         util.PtrInt32(int32(0)),
		PageSize:       util.PtrInt32(int32(0)),
	}
	result := &QueryChargeItemBillResponse{}
	result, err := FINANCE_CLIENT.QueryChargeItemBill(queryChargeItemBillRequest)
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
func TestClient_QueryCostShareBill(t *testing.T) {
	queryCostShareBillRequest := &QueryCostShareBillRequest{
		Month:             util.PtrString(""),
		StartDay:          util.PtrString(""),
		EndDay:            util.PtrString(""),
		QueryAccountId:    util.PtrString(""),
		ProductType:       util.PtrString(""),
		ServiceType:       util.PtrString(""),
		ShowDeductPrice:   util.PtrBool(false),
		ShowControversial: util.PtrBool(false),
		DisplaySystemUnit: util.PtrString(""),
		PageNo:            util.PtrInt32(int32(0)),
		PageSize:          util.PtrInt32(int32(0)),
	}
	result := &QueryCostShareBillResponse{}
	result, err := FINANCE_CLIENT.QueryCostShareBill(queryCostShareBillRequest)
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
func TestClient_QueryCostSplitBill(t *testing.T) {
	queryCostSplitBillRequest := &QueryCostSplitBillRequest{
		Month:          util.PtrString(""),
		StartDay:       util.PtrString(""),
		EndDay:         util.PtrString(""),
		QueryAccountId: util.PtrString(""),
		ProductType:    util.PtrString(""),
		ServiceType:    util.PtrString(""),
		InstanceId:     util.PtrString(""),
		PageNo:         util.PtrInt32(int32(0)),
		PageSize:       util.PtrInt32(int32(0)),
	}
	result := &QueryCostSplitBillResponse{}
	result, err := FINANCE_CLIENT.QueryCostSplitBill(queryCostSplitBillRequest)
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
func TestClient_QueryMonthlyProductBill(t *testing.T) {
	queryMonthlyProductBillRequest := &QueryMonthlyProductBillRequest{
		BillMonth:      util.PtrString(""),
		StartDay:       util.PtrString(""),
		EndDay:         util.PtrString(""),
		ServiceType:    util.PtrString(""),
		ProductType:    util.PtrString(""),
		QueryAccountId: util.PtrString(""),
	}
	result := &QueryMonthlyProductBillResponse{}
	result, err := FINANCE_CLIENT.QueryMonthlyProductBill(queryMonthlyProductBillRequest)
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
func TestClient_QueryResourceMonthBill(t *testing.T) {
	queryResourceMonthBillRequest := &QueryResourceMonthBillRequest{
		ProductType:       util.PtrString(""),
		Month:             util.PtrString(""),
		BeginTime:         util.PtrString(""),
		EndTime:           util.PtrString(""),
		Granularity:       util.PtrString(""),
		ServiceType:       util.PtrString(""),
		InstanceId:        util.PtrString(""),
		QueryAccountId:    util.PtrString(""),
		ShowControversial: util.PtrBool(false),
		DisplaySystemUnit: util.PtrString(""),
		PageNo:            util.PtrInt32(int32(0)),
		PageSize:          util.PtrInt32(int32(0)),
	}
	result := &QueryResourceMonthBillResponse{}
	result, err := FINANCE_CLIENT.QueryResourceMonthBill(queryResourceMonthBillRequest)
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
