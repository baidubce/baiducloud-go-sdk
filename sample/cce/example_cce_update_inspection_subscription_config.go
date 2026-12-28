package ccesample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/cce"
)

func UpdateInspectionSubscriptionConfig() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := cce.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	InspectionConfig := &cce.InspectionConfig{
		IsInspectionEnabled: util.PtrBool(false),
		InspectionFrequency: util.PtrString(""),
	}
	SubscriptionConfig := &cce.SubscriptionConfig{
		IsSubscriptionEnabled: util.PtrBool(false),
		SubscriptionFrequency: util.PtrString(""),
		ReceiveMethod:         [][]string{},
	}
	updateInspectionSubscriptionConfigRequest := &cce.UpdateInspectionSubscriptionConfigRequest{
		ClusterID:          util.PtrString(""),
		InspectionConfig:   InspectionConfig,
		SubscriptionConfig: SubscriptionConfig,
	}
	err = client.UpdateInspectionSubscriptionConfig(updateInspectionSubscriptionConfigRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
