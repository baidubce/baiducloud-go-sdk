package kmssample

import (
	"fmt"

	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/kms"
)

func Decrypt() {
	endpoint := kms.DEFAULT_ENDPOINT

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := kms.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	decryptRequest := &kms.DecryptRequest{
		KeyId:         util.PtrString("Your Key ID"),
		Ciphertext:    util.PtrString("Your Base64 Ciphertext"),
		AlgorithmMode: util.PtrString("GCM"),
	}
	result, err := client.Decrypt(decryptRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
		return
	}
	fmt.Println("decrypted:", result.Plaintext != nil)
}
