package waf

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
	WAF_CLIENT *Client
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
	WAF_CLIENT, _ = NewClient(confObj.AK, confObj.SK, confObj.Endpoint)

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

func TestClient_CustomRuleList(t *testing.T) {
	customRuleListRequest := &CustomRuleListRequest{
		PageNo:    util.PtrInt32(int32(0)),
		PageSize:  util.PtrInt32(int32(0)),
		Action:    util.PtrString(""),
		WafSwitch: util.PtrInt32(int32(0)),
		Subdomain: []*string{},
		RuleID:    util.PtrString(""),
		RuleName:  util.PtrString(""),
	}
	result := &CustomRuleListResponse{}
	result, err := WAF_CLIENT.CustomRuleList(customRuleListRequest)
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
func TestClient_DomainList(t *testing.T) {
	domainListRequest := &DomainListRequest{
		PageNo:        util.PtrInt32(int32(0)),
		PageSize:      util.PtrInt32(int32(0)),
		WafType:       util.PtrString(""),
		InstanceName:  util.PtrString(""),
		InstanceID:    util.PtrString(""),
		Subdomain:     util.PtrString(""),
		DefenseSwitch: util.PtrInt32(int32(0)),
		HcStatus:      util.PtrInt32(int32(0)),
	}
	result := &DomainListResponse{}
	result, err := WAF_CLIENT.DomainList(domainListRequest)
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
func TestClient_InstanceList(t *testing.T) {
	instanceListRequest := &InstanceListRequest{
		Domain:       util.PtrString(""),
		PageNo:       util.PtrString(""),
		PageSize:     util.PtrString(""),
		Status:       util.PtrInt32(int32(0)),
		InstanceName: util.PtrString(""),
		InstanceId:   util.PtrString(""),
		WafType:      util.PtrString(""),
	}
	result := &InstanceListResponse{}
	result, err := WAF_CLIENT.InstanceList(instanceListRequest)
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
func TestClient_WhiteRuleList(t *testing.T) {
	whiteRuleListRequest := &WhiteRuleListRequest{
		PageNo:    util.PtrInt32(int32(0)),
		PageSize:  util.PtrInt32(int32(0)),
		WafSwitch: util.PtrInt32(int32(0)),
		Subdomain: []*string{},
		RuleID:    util.PtrString(""),
		RuleName:  util.PtrString(""),
	}
	result := &WhiteRuleListResponse{}
	result, err := WAF_CLIENT.WhiteRuleList(whiteRuleListRequest)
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
