package ndssample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/nds"
)

func CreateAnalysisPath() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := nds.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	createAnalysisPathRequest := &nds.CreateAnalysisPathRequest{
		ClientToken:  util.PtrString(""),
		Name:         util.PtrString(""),
		Description:  util.PtrString(""),
		SourceType:   util.PtrString(""),
		SourceRegion: util.PtrString(""),
		SourceVpcId:  util.PtrString(""),
		SourceIp:     util.PtrString(""),
		SourcePort:   util.PtrInt32(int32(0)),
		SourceId:     util.PtrString(""),
		DestType:     util.PtrString(""),
		DestRegion:   util.PtrString(""),
		DestVpcId:    util.PtrString(""),
		DestIp:       util.PtrString(""),
		DestPort:     util.PtrInt32(int32(0)),
		DestId:       util.PtrString(""),
		Protocol:     util.PtrString(""),
	}
	result, err := client.CreateAnalysisPath(createAnalysisPathRequest)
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
