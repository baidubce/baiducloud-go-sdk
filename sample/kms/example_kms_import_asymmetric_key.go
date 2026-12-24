package kmssample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/kms"
)

func ImportAsymmetricKey() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := kms.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	importAsymmetricKeyRequest := &kms.ImportAsymmetricKeyRequest{
		Action:                             util.PtrString(""),
		KeyId:                              util.PtrString(""),
		ImportToken:                        util.PtrString(""),
		EncryptedKeyEncryptionKey:          util.PtrString(""),
		AsymmetricKeySpec:                  util.PtrString(""),
		AsymmetricKeyUsage:                 util.PtrString(""),
		EncryptedRsaKey:                    nil,
		EncryptedRsaKeyPublicKeyDer:        util.PtrString(""),
		EncryptedRsaKeyEncryptedD:          util.PtrString(""),
		EncryptedRsaKeyEncryptedP:          util.PtrString(""),
		EncryptedRsaKeyEncryptedQ:          util.PtrString(""),
		EncryptedRsaKeyEncryptedDp:         util.PtrString(""),
		EncryptedRsaKeyEncryptedDq:         util.PtrString(""),
		EncryptedRsaKeyEncryptedQinv:       util.PtrString(""),
		EncryptedSm2Key:                    nil,
		EncryptedSm2KeyPublicKeyDer:        util.PtrString(""),
		EncryptedSm2KeyEncryptedPrivateKey: util.PtrString(""),
	}
	err = client.ImportAsymmetricKey(importAsymmetricKeyRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
