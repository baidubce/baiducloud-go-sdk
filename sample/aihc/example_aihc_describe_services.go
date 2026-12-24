package aihcsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/aihc"
)

func DescribeServices() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := aihc.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	describeServicesRequest := &aihc.DescribeServicesRequest{
		PageNumber:  util.PtrInt32(int32(0)),
		PageSize:    util.PtrInt32(int32(0)),
		OrderBy:     util.PtrString(""),
		Order:       util.PtrString(""),
		Keyword:     util.PtrString(""),
		Description: util.PtrString(""),
	}
	result, err := client.DescribeServices(describeServicesRequest)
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
