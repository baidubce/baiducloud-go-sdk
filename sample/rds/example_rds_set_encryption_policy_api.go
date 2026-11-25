package rdssample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/rds"
)

func SetEncryptionPolicyApi() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := rds.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	BackupPolicy := &rds.UpdateEncryptPolicyRequest{
		EncryptStrategy: &rds.EncryptPolicyRequest{
			EncryptEnable:            util.PtrBool(false),
			KeyManagementType:        util.PtrString(""),
			KeyManagementServiceName: util.PtrString(""),
			SecretKeyID:              util.PtrString(""),
		},
	}
	setEncryptionPolicyApiRequest := &rds.SetEncryptionPolicyApiRequest{
		InstanceId:   util.PtrString(""),
		BackupPolicy: BackupPolicy,
	}
	err = client.SetEncryptionPolicyApi(setEncryptionPolicyApiRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
