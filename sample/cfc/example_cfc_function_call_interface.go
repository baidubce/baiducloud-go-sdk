package cfcsample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/cfc"
)

func FunctionCallInterface() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := cfc.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	functionCallInterfaceRequest := &cfc.FunctionCallInterfaceRequest{
		FunctionName:   util.PtrString(""),
		InvocationType: util.PtrString(""),
		LogType:        util.PtrString(""),
		Qualifier:      util.PtrString(""),
	}
	err = client.FunctionCallInterface(functionCallInterfaceRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
