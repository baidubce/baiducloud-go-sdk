package kmssample

import (
	"fmt"

	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/kms"
)

func ImportKey() {
	endpoint := kms.DEFAULT_ENDPOINT

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := kms.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	importKeyRequest := &kms.ImportKeyRequest{
		KeyId:        util.PtrString("Your Key ID"),
		ImportToken:  util.PtrString("Your Import Token"),
		EncryptedKey: util.PtrString("Your Encrypted Key"),
		KeySpec:      util.PtrString("AES_256"),
		KeyUsage:     util.PtrString("ENCRYPT_DECRYPT"),
	}
	err = client.ImportKey(importKeyRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
