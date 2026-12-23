package wafsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/waf"
)

func InstanceList() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := waf.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	instanceListRequest := &waf.InstanceListRequest{
		Domain:       util.PtrString(""),
		PageNo:       util.PtrString(""),
		PageSize:     util.PtrString(""),
		Status:       util.PtrInt32(int32(0)),
		InstanceName: util.PtrString(""),
		InstanceId:   util.PtrString(""),
		WafType:      util.PtrString(""),
	}
	result, err := client.InstanceList(instanceListRequest)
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
