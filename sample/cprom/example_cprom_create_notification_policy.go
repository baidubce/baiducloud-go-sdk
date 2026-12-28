package cpromsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/cprom"
)

func CreateNotificationPolicy() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := cprom.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	RepeatNotifyConfig := &cprom.RepeatNotifyConfig{
		Enabled:      util.PtrBool(false),
		IntervalHour: util.PtrInt32(int32(0)),
		IntervalMin:  util.PtrInt32(int32(0)),
		MaxCount:     util.PtrInt32(int32(0)),
		Strategy:     util.PtrString(""),
	}
	createNotificationPolicyRequest := &cprom.CreateNotificationPolicyRequest{
		NotifyRuleName:     util.PtrString(""),
		StartTime:          util.PtrString(""),
		EndTime:            util.PtrString(""),
		Channel:            []*string{},
		ReceiverType:       util.PtrString(""),
		Users:              []*cprom.User{},
		UserGroups:         []*cprom.UserGroup{},
		WebhookConfigList:  []*cprom.CallbackConfig{},
		EscalateConfigList: []*cprom.EscalateParam{},
		RepeatNotifyConfig: RepeatNotifyConfig,
	}
	result, err := client.CreateNotificationPolicy(createNotificationPolicyRequest)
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
