package blssample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/bls"
)

func ModifyTaskV3() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := bls.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	modifyTaskV3Request := &bls.ModifyTaskV3Request{
		TaskID: util.PtrString(""),
		Start:  util.PtrString(""),
		Pause:  util.PtrString(""),
		Delete: util.PtrString(""),
	}
	err = client.ModifyTaskV3(modifyTaskV3Request)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
