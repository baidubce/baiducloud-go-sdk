package ndssample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/nds"
)

func StartMirrorSession() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := nds.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	startMirrorSessionRequest := &nds.StartMirrorSessionRequest{
		TrafficMirrorSessionId: util.PtrString(""),
		Action:                 util.PtrString(""),
		ClientToken:            util.PtrString(""),
	}
	err = client.StartMirrorSession(startMirrorSessionRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
