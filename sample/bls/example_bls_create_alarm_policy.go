package blssample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/bls"
)

func CreateAlarmPolicy() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := bls.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	Schedule := &bls.Schedule{
		IntervalMinute: util.PtrInt32(int32(0)),
		FixTimeMinute:  util.PtrInt32(int32(0)),
		DayOfWeek:      util.PtrInt32(int32(0)),
	}
	createAlarmPolicyRequest := &bls.CreateAlarmPolicyRequest{
		Name:                 util.PtrString(""),
		Objects:              []*bls.LogStore{},
		Targets:              []*bls.Target{},
		TriggerConditions:    []*bls.TriggerCondition{},
		Groups:               []*string{},
		Schedule:             Schedule,
		PendingCount:         util.PtrInt32(int32(0)),
		RepeatIntervalMinute: util.PtrInt32(int32(0)),
		RecoverWithoutNotice: util.PtrBool(false),
		State:                util.PtrString(""),
		NoticeState:          util.PtrString(""),
		Notices:              []*bls.Notice{},
		NoticeRawLogs:        []*bls.NoticeRawLog{},
	}
	result, err := client.CreateAlarmPolicy(createAlarmPolicyRequest)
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
