package mongodbsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/mongodb"
)

func AddShardSetInstanceComponent() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := mongodb.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	addShardSetInstanceComponentRequest := &mongodb.AddShardSetInstanceComponentRequest{
		ClientToken:        util.PtrString(""),
		DbInstanceId:       util.PtrString(""),
		NodeCpuCount:       util.PtrInt32(int32(0)),
		NodeMemoryCapacity: util.PtrInt32(int32(0)),
		NodeStorage:        util.PtrInt32(int32(0)),
		NodeType:           util.PtrString(""),
		PurchaseCount:      util.PtrInt32(int32(0)),
	}
	result, err := client.AddShardSetInstanceComponent(addShardSetInstanceComponentRequest)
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
