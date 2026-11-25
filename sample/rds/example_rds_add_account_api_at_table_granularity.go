package rdssample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/rds"
)

func AddAccountApiAtTableGranularity() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := rds.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	Privilege := &rds.TableLevelPrivilegeRequest{
		RdsType:   util.PtrString(""),
		Globals:   []*string{},
		Databases: []*rds.TableLevelDbPrivilege{},
		Tables:    []*rds.TableLevelTbPrivilege{},
		Proxys:    []*rds.ProxyWrFlagInfo{},
	}
	addAccountApiAtTableGranularityRequest := &rds.AddAccountApiAtTableGranularityRequest{
		InstanceId:    util.PtrString(""),
		User:          util.PtrString(""),
		Host:          util.PtrString(""),
		Password:      util.PtrString(""),
		RdsType:       util.PtrString(""),
		SuperUserFlag: util.PtrString(""),
		Remark:        util.PtrString(""),
		Privilege:     Privilege,
	}
	err = client.AddAccountApiAtTableGranularity(addAccountApiAtTableGranularityRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
