package mongodbsample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/mongodb"
)

func ChangeBackupStrategy() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := mongodb.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	changeBackupStrategyRequest := &mongodb.ChangeBackupStrategyRequest{
		DbInstanceId:              util.PtrString(""),
		AutoBackupEnable:          util.PtrString(""),
		PreferredBackupPeriod:     util.PtrString(""),
		PreferredBackupTime:       util.PtrString(""),
		BackupMethod:              util.PtrString(""),
		EnableIncrementBackup:     util.PtrInt32(int32(0)),
		BackupRetentionPeriod:     util.PtrInt32(int32(0)),
		IncrBackupRetentionPeriod: util.PtrInt32(int32(0)),
	}
	err = client.ChangeBackupStrategy(changeBackupStrategyRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
