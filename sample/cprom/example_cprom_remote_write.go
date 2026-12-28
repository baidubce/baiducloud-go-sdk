package cpromsample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/cprom"
	"os"
)

func RemoteWrite() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := cprom.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	body, err := os.Open("path/to/your/file")
	if err != nil {
		fmt.Println("open file err:", err)
		return
	}
	defer body.Close()
	remoteWriteRequest := &cprom.RemoteWriteRequest{
		RemoteWriteUrl:  util.PtrString(""),
		ContentType:     util.PtrString(""),
		ContentEncoding: util.PtrString(""),
		InstanceId:      util.PtrString(""),
		Authorization:   util.PtrString(""),
		Body:            body,
	}
	err = client.RemoteWrite(remoteWriteRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
