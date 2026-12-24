package cfcsample

import (
	"encoding/json"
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
		FunctionName:       util.PtrString(""),
		Runtime:            util.PtrString(""),
		Code:               Code,
		Publish:            util.PtrBool(false),
		Description:        util.PtrString(""),
		Handler:            util.PtrString(""),
		MemorySize:         util.PtrInt32(int32(0)),
		Timeout:            util.PtrInt32(int32(0)),
		Environment:        Environment,
		Role:               util.PtrString(""),
		LogType:            util.PtrString(""),
		LogBosDir:          util.PtrString(""),
		BlsLogSet:          util.PtrString(""),
		DeadLetterTopic:    util.PtrString(""),
		VpcConfig:          VpcConfig,
		PodConcurrentQuota: util.PtrInt32(int32(0)),
		ServiceName:        util.PtrString(""),
	}
	result, err := client.CreateFunction(createFunctionRequest)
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
