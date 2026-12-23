package kmssample

import (
	"encoding/json"
	"fmt"

	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/kms"
)

func ScheduleKeyDeletion() {
	endpoint := kms.DEFAULT_ENDPOINT

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := kms.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	scheduleKeyDeletionRequest := &kms.ScheduleKeyDeletionRequest{
		KeyId:               util.PtrString("Your Key ID"),
		PendingWindowInDays: util.PtrInt32(7),
	}
	result, err := client.ScheduleKeyDeletion(scheduleKeyDeletionRequest)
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
