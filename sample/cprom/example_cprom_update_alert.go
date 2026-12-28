package cpromsample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/cprom"
)

func UpdateAlert() {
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
	updateAlertRequest := &cprom.UpdateAlertRequest{
		AlertingRuleId: util.PtrString(""),
		InstanceId:     util.PtrString(""),
		AlertName:      util.PtrString(""),
		Expr:           util.PtrString(""),
		CpromFor:       util.PtrString(""),
		Description:    util.PtrString(""),
		NotifyRuleId:   util.PtrString(""),
		Severity:       util.PtrString(""),
		Enable:         util.PtrBool(false),
		Labels:         &Labels,
		Annotations:    &Annotations,
	}
	err = client.UpdateAlert(updateAlertRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
