package cpromsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/cprom"
)

func CreateAlert() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := cprom.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	Labels := make(map[string]string)
	Annotations := make(map[string]string)
	createAlertRequest := &cprom.CreateAlertRequest{
		InstanceId:   util.PtrString(""),
		AlertName:    util.PtrString(""),
		Expr:         util.PtrString(""),
		CpromFor:     util.PtrString(""),
		Description:  util.PtrString(""),
		NotifyRuleId: util.PtrString(""),
		Enable:       util.PtrBool(false),
		Severity:     util.PtrString(""),
		Labels:       &Labels,
		Annotations:  &Annotations,
	}
	result, err := client.CreateAlert(createAlertRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
}
