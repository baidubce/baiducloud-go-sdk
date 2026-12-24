package cfcsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/cfc"
)

func UpdateEventSourceMapping() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := cfc.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	updateEventSourceMappingRequest := &cfc.UpdateEventSourceMappingRequest{
		UUID:             util.PtrString(""),
		BatchSize:        util.PtrInt32(int32(0)),
		Enabled:          util.PtrBool(false),
		FunctionName:     util.PtrString(""),
		EventSourceBrn:   util.PtrString(""),
		CfcType:          util.PtrString(""),
		MetaHostEndpoint: util.PtrString(""),
		MetaHostPort:     util.PtrInt32(int32(0)),
		ClusterName:      util.PtrString(""),
		PipeName:         util.PtrString(""),
		PipeletNum:       util.PtrInt32(int32(0)),
		StartPoint:       util.PtrInt64(int64(0)),
		ACLName:          util.PtrString(""),
		ACLPassword:      util.PtrString(""),
	}
	result, err := client.UpdateEventSourceMapping(updateEventSourceMappingRequest)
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
