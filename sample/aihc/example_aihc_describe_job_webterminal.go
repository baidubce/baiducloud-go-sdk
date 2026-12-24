package aihcsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/aihc"
)

func DescribeJobWebterminal() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := aihc.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	describeJobWebterminalRequest := &aihc.DescribeJobWebterminalRequest{
		ResourcePoolId:         util.PtrString(""),
		QueueID:                util.PtrString(""),
		JobId:                  util.PtrString(""),
		PodName:                util.PtrString(""),
		HandshakeTimeoutSecond: util.PtrString(""),
		PingTimeoutSecond:      util.PtrString(""),
	}
	result, err := client.DescribeJobWebterminal(describeJobWebterminalRequest)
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
