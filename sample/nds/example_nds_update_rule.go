package ndssample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/nds"
)

func UpdateRule() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := nds.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	updateRuleRequest := &nds.UpdateRuleRequest{
		TrafficMirrorRuleId: util.PtrString(""),
		Action:              util.PtrString(""),
		ClientToken:         util.PtrString(""),
		Strategy:            util.PtrString(""),
		Description:         util.PtrString(""),
		Direction:           util.PtrString(""),
		Priority:            util.PtrInt32(int32(0)),
		Protocol:            util.PtrString(""),
		SrcIp:               util.PtrString(""),
		SrcPortRange:        util.PtrString(""),
		DestIp:              util.PtrString(""),
		DestPortRange:       util.PtrString(""),
	}
	err = client.UpdateRule(updateRuleRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
