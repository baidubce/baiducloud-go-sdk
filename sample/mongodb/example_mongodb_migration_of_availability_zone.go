package mongodbsample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/mongodb"
)

func MigrationOfAvailabilityZone() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := mongodb.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	Subnets := &mongodb.SubnetModel{
		ZoneName: util.PtrString(""),
		SubnetId: util.PtrString(""),
	}
	Members := &mongodb.MemberMode{
		SubnetId: util.PtrString(""),
		Role:     util.PtrString(""),
	}
	migrationOfAvailabilityZoneRequest := &mongodb.MigrationOfAvailabilityZoneRequest{
		DbInstanceId: util.PtrString(""),
		Subnets:      Subnets,
		SubnetId:     util.PtrString(""),
		ZoneName:     util.PtrString(""),
		Members:      Members,
		Role:         util.PtrString(""),
	}
	err = client.MigrationOfAvailabilityZone(migrationOfAvailabilityZoneRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
