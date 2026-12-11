package ndssample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/nds"
)

func DeleteRuleGroup() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := nds.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	deleteRuleGroupRequest := &nds.DeleteRuleGroupRequest{
		TrafficMirrorRuleGroupId: util.PtrString(""),
		ClientToken:              util.PtrString(""),
	}
	err = client.DeleteRuleGroup(deleteRuleGroupRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
