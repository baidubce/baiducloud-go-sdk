package kmssample

import (
	"fmt"

	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/kms"
)

func GetSecretValue() {
	endpoint := kms.DEFAULT_ENDPOINT

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := kms.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	getSecretValueRequest := &kms.GetSecretValueRequest{
		SecretId:      util.PtrString("Your Secret ID"),
		SecretVersion: util.PtrString("v1"),
	}
	result, err := client.GetSecretValue(getSecretValueRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
		return
	}
	fmt.Println("received secret version:", util.StringValue(result.SecretVersion))
}
