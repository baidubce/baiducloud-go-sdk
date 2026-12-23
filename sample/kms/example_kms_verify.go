package kmssample

import (
	"encoding/json"
	"fmt"

	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/kms"
)

func Verify() {
	endpoint := kms.DEFAULT_ENDPOINT

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := kms.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	verifyRequest := &kms.VerifyRequest{
		KeyId:       util.PtrString("Your RSA Key ID"),
		Algorithm:   util.PtrString("RSA_PKCS1_SHA_256"),
		Message:     util.PtrString("dGVzdA=="),
		MessageType: util.PtrString("RAW"),
		Signature:   util.PtrString("Your Base64 Signature"),
	}
	result, err := client.Verify(verifyRequest)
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
