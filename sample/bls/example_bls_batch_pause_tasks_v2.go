package blssample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/services/bls"
)

func BatchPauseTasksV2() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := bls.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	batchPauseTasksV2Request := &bls.BatchPauseTasksV2Request{
		Tasks: []*bls.Task{},
	}
	err = client.BatchPauseTasksV2(batchPauseTasksV2Request)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
