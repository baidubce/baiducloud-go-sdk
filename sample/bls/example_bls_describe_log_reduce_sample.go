package blssample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/bls"
)

func DescribeLogReduceSample() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := bls.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	describeLogReduceSampleRequest := &bls.DescribeLogReduceSampleRequest{
		Action:        util.PtrString(""),
		Id:            util.PtrString(""),
		Pattern:       util.PtrString(""),
		PatternRegexp: util.PtrString(""),
		StartDateTime: util.PtrString(""),
		EndDateTime:   util.PtrString(""),
		Limit:         util.PtrInt32(int32(0)),
	}
	result, err := client.DescribeLogReduceSample(describeLogReduceSampleRequest)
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
