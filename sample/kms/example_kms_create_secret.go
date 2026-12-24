package kmssample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/kms"
)

func CreateSecret() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := kms.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	createSecretRequest := &kms.CreateSecretRequest{
		Action:           util.PtrString(""),
		SecreteName:      util.PtrString(""),
		SecretType:       util.PtrString(""),
		SecretData:       util.PtrString(""),
		KmsKeyId:         util.PtrString(""),
		RdsInstanceId:    util.PtrString(""),
		BccInstanceId:    util.PtrString(""),
		Description:      util.PtrString(""),
		RotateEnable:     util.PtrBool(false),
		RotateInterval:   util.PtrInt32(int32(0)),
		SecretVersion:    util.PtrString(""),
		Accounts:         []*kms.AccountModel{},
		AccountsAccount:  util.PtrString(""),
		AccountsPassword: util.PtrString(""),
		UserName:         util.PtrString(""),
		Password:         util.PtrString(""),
		PrivateKey:       util.PtrString(""),
		PublicKey:        util.PtrString(""),
	}
	result, err := client.CreateSecret(createSecretRequest)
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
