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
	EncryptedRsaKey := &kms.EncryptedRsaKey{
		PublicKeyDer:  util.PtrString(""),
		EncryptedD:    util.PtrString(""),
		EncryptedP:    util.PtrString(""),
		EncryptedQ:    util.PtrString(""),
		EncryptedDp:   util.PtrString(""),
		EncryptedDq:   util.PtrString(""),
		EncryptedQinv: util.PtrString(""),
	}
	EncryptedSm2Key := &kms.EncryptedSm2Key{
		PublicKeyDer:        util.PtrString(""),
		EncryptedPrivateKey: util.PtrString(""),
	}
	importAsymmetricKeyRequest := &kms.ImportAsymmetricKeyRequest{
		KeyId:                     util.PtrString(""),
		ImportToken:               util.PtrString(""),
		EncryptedKeyEncryptionKey: util.PtrString(""),
		AsymmetricKeySpec:         util.PtrString(""),
		AsymmetricKeyUsage:        util.PtrString(""),
		EncryptedRsaKey:           EncryptedRsaKey,
		EncryptedSm2Key:           EncryptedSm2Key,
	}
	err = client.ImportAsymmetricKey(importAsymmetricKeyRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
