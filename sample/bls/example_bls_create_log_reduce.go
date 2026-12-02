package blssample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/bls"
)

func CreateLogReduce() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := bls.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	createLogReduceRequest := &bls.CreateLogReduceRequest{
		Action:        util.PtrString(""),
		Project:       util.PtrString(""),
		LogstoreName:  util.PtrString(""),
		LogStreamName: util.PtrString(""),
		Query:         util.PtrString(""),
		SourceFields:  []*string{},
		AggFields:     []*string{},
		From:          util.PtrString(""),
		To:            util.PtrString(""),
		Params:        nil,
	}
	result, err := client.CreateLogReduce(createLogReduceRequest)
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
