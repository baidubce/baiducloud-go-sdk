package apmsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/apm"
)

func CreateScoreConfig() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := apm.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	createScoreConfigRequest := &apm.CreateScoreConfigRequest{
		Name:        util.PtrString(""),
		DataType:    util.PtrString(""),
		EnumValues:  []*string{},
		MultiSelect: util.PtrBool(false),
		Min:         util.PtrFloat64(float64(0)),
		Max:         util.PtrFloat64(float64(0)),
		Description: util.PtrString(""),
		Rule:        util.PtrString(""),
	}
	result, err := client.CreateScoreConfig(createScoreConfigRequest)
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
