package apmsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/apm"
)

func UpdateEvaluator() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := apm.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	Judgement := &apm.EvalJudgementRequest{
		Prompt:   util.PtrString(""),
		SkillIds: []*string{},
		Code: &apm.EvalCode{
			Language:       util.PtrString(""),
			Source:         util.PtrString(""),
			TimeoutSeconds: util.PtrInt32(int32(0)),
		},
		Score: &apm.EvalScoreField{
			DataType:    util.PtrString(""),
			Min:         util.PtrFloat64(float64(0)),
			Max:         util.PtrFloat64(float64(0)),
			EnumValues:  []*string{},
			MultiSelect: util.PtrBool(false),
			Rule:        util.PtrString(""),
		},
	}
	updateEvaluatorRequest := &apm.UpdateEvaluatorRequest{
		Id:          util.PtrString(""),
		Name:        util.PtrString(""),
		Description: util.PtrString(""),
		Tags:        []*string{},
		Method:      util.PtrString(""),
		Granules:    []*string{},
		Judgement:   Judgement,
	}
	result, err := client.UpdateEvaluator(updateEvaluatorRequest)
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
