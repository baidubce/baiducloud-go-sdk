package cfcsample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/cfc"
)

func CreateFunction() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := cfc.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	Code := &cfc.Code{
		ZipFile:   util.PtrString(""),
		Publish:   util.PtrBool(false),
		BosBucket: util.PtrString(""),
		BosObject: util.PtrString(""),
	}
	Environment := &cfc.Environment{
		Variables: nil,
	}
	VpcConfig := &cfc.VpcConfig{
		VpcId:            util.PtrString(""),
		SubnetIds:        []*string{},
		SecurityGroupIds: []*string{},
	}
	createFunctionRequest := &cfc.CreateFunctionRequest{
		Code:            Code,
		Description:     util.PtrString(""),
		Environment:     Environment,
		FunctionName:    util.PtrString(""),
		Handler:         util.PtrString(""),
		MemorySize:      util.PtrInt32(int32(0)),
		Runtime:         util.PtrString(""),
		Timeout:         util.PtrInt32(int32(0)),
		LogType:         util.PtrString(""),
		LogBosDir:       util.PtrString(""),
		VpcConfig:       VpcConfig,
		DeadLetterTopic: util.PtrString(""),
	}
	err = client.CreateFunction(createFunctionRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
