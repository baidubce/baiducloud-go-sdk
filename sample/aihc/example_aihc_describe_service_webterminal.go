package aihcsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/aihc"
)

func DescribeServiceWebterminal() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := aihc.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	describeServiceWebterminalRequest := &aihc.DescribeServiceWebterminalRequest{
		ServiceId:              util.PtrString(""),
		InstanceId:             util.PtrString(""),
		ResourcePoolId:         util.PtrString(""),
		Queue:                  util.PtrString(""),
		ResourcePoolType:       util.PtrString(""),
		CommandType:            util.PtrString(""),
		HandshakeTimeoutSecond: util.PtrInt32(int32(0)),
		PingTimeoutSecond:      util.PtrInt32(int32(0)),
	}
	result, err := client.DescribeServiceWebterminal(describeServiceWebterminalRequest)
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
