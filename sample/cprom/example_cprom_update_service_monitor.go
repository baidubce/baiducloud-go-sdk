package cpromsample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/cprom"
)

func UpdateServiceMonitor() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := cprom.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	ServiceMonitor := &cprom.ServiceMonitor{
		ApiVersion: util.PtrString(""),
		Kind:       util.PtrString(""),
		Metadata: &cprom.ObjectMeta{
			Name:      util.PtrString(""),
			Namespace: util.PtrString(""),
		},
		Spec: &cprom.ServiceMonitorSpec{
			Endpoints: []*cprom.ServiceMonitorEndpoint{},
			NamespaceSelector: &cprom.NamespaceSelector{
				MatchNames: []*string{},
			},
			Selector: &cprom.LabelSelector{
				MatchLabels: nil,
			},
		},
	}
	updateServiceMonitorRequest := &cprom.UpdateServiceMonitorRequest{
		ServiceMonitorName: util.PtrString(""),
		InstanceId:         util.PtrString(""),
		AgentId:            util.PtrString(""),
		Enable:             util.PtrString(""),
		ServiceMonitor:     ServiceMonitor,
	}
	err = client.UpdateServiceMonitor(updateServiceMonitorRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
