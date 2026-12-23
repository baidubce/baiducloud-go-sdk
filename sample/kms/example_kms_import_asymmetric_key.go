package kmssample

import (
	"fmt"

	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/kms"
)

func ImportAsymmetricKey() {
	endpoint := kms.DEFAULT_ENDPOINT

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := kms.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	importAsymmetricKeyRequest := &kms.ImportAsymmetricKeyRequest{
		KeyId:                     util.PtrString("Your Key ID"),
		ImportToken:               util.PtrString("Your Import Token"),
		EncryptedKeyEncryptionKey: util.PtrString("Your Wrapped Key"),
		AsymmetricKeySpec:         util.PtrString("SM2_256"),
		AsymmetricKeyUsage:        util.PtrString("ENCRYPT_DECRYPT"),
		EncryptedSm2Key: &kms.EncryptedSm2Key{
			PublicKeyDer:        util.PtrString("Your Base64 Public Key DER"),
			EncryptedPrivateKey: util.PtrString("Your Encrypted Private Key"),
		},
	}
	err = client.ImportAsymmetricKey(importAsymmetricKeyRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
