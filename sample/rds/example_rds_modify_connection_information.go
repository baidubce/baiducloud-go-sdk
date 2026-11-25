package rdssample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/rds"
)

func ModifyConnectionInformation() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := rds.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	Endpoint := &rds.InstanceDict{
		Port:    util.PtrInt32(int32(0)),
		VnetIp:  util.PtrString(""),
		InetIp:  util.PtrString(""),
		Address: util.PtrString(""),
	}
	modifyConnectionInformationRequest := &rds.ModifyConnectionInformationRequest{
		SourceAppId:    util.PtrString(""),
		RoGroupId:      util.PtrString(""),
		RoGroupName:    util.PtrString(""),
		Endpoint:       Endpoint,
		LeastAppAmount: util.PtrInt32(int32(0)),
		DelayThreshold: util.PtrInt32(int32(0)),
		Port:           util.PtrInt32(int32(0)),
		VnetIp:         util.PtrString(""),
		InetIp:         util.PtrString(""),
		Address:        util.PtrString(""),
	}
	err = client.ModifyConnectionInformation(modifyConnectionInformationRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
