package cfcsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/cfc"
)

func CreateEventSourceMapping() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := cfc.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	createEventSourceMappingRequest := &cfc.CreateEventSourceMappingRequest{
		FunctionName:              util.PtrString(""),
		EventSourceBrn:            util.PtrString(""),
		StartingPosition:          util.PtrString(""),
		BatchSize:                 util.PtrInt32(int32(0)),
		Enabled:                   util.PtrBool(false),
		CfcType:                   util.PtrString(""),
		StartingPositionTimestamp: util.PtrString(""),
		ClusterID:                 util.PtrString(""),
		ConsumerGroupId:           util.PtrString(""),
		UserName:                  util.PtrString(""),
		Password:                  util.PtrString(""),
		MetaHostEndpoint:          util.PtrString(""),
		MetaHostPort:              util.PtrInt32(int32(0)),
		ClusterName:               util.PtrString(""),
		PipeName:                  util.PtrString(""),
		PipeletNum:                util.PtrInt32(int32(0)),
		StartPoint:                util.PtrInt64(int64(0)),
		ACLName:                   util.PtrString(""),
		ACLPassword:               util.PtrString(""),
	}
	result, err := client.CreateEventSourceMapping(createEventSourceMappingRequest)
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
