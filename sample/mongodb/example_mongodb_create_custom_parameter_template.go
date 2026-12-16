package mongodbsample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/mongodb"
)

func CreateCustomParameterTemplate() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := mongodb.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	Parameters := &mongodb.Array{
		Name:               util.PtrString(""),
		Value:              util.PtrString(""),
		Uuid:               util.PtrString(""),
		InstanceName:       util.PtrString(""),
		InstanceId:         util.PtrString(""),
		InstanceUuid:       util.PtrString(""),
		Region:             util.PtrString(""),
		Zone:               util.PtrString(""),
		Status:             util.PtrString(""),
		CreateTime:         util.PtrString(""),
		ApplyTime:          util.PtrString(""),
		Deleted:            util.PtrBool(false),
		DefaultValue:       util.PtrString(""),
		Candidates:         util.PtrString(""),
		NeedRestart:        util.PtrBool(false),
		Modifiable:         util.PtrBool(false),
		DescriptionChinese: util.PtrString(""),
		DescriptionEnglish: util.PtrString(""),
	}
	createCustomParameterTemplateRequest := &mongodb.CreateCustomParameterTemplateRequest{
		Name:             util.PtrString(""),
		ClusterType:      util.PtrString(""),
		EngineVersion:    util.PtrString(""),
		Description:      util.PtrString(""),
		SourceTemplateId: util.PtrString(""),
		Parameters:       Parameters,
		ParametersName:   util.PtrString(""),
		ParametersValue:  util.PtrString(""),
	}
	err = client.CreateCustomParameterTemplate(createCustomParameterTemplateRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
	}
}
